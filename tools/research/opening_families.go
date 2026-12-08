package main

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/aes"
	"crypto/cipher"
	cryptorand "crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/corentings/chess/v2"
	"github.com/philyawj/Pandafish/internal/rulesoracle"
)

const familyPly = 4

type openingSample struct {
	moves []string
	keys  []string
}

type familyGraph struct {
	parent map[string]string
	seen   map[string]string
}

func newFamilyGraph() *familyGraph {
	return &familyGraph{make(map[string]string), make(map[string]string)}
}

func (g *familyGraph) root(id string) string {
	parent, seen := g.parent[id]
	if !seen {
		g.parent[id] = id
		return id
	}
	if parent != id {
		g.parent[id] = g.root(parent)
	}
	return g.parent[id]
}

func (g *familyGraph) add(sample openingSample) string {
	id := strings.Join(sample.moves[:familyPly], " ")
	g.root(id)
	for _, key := range sample.keys {
		if prior, ok := g.seen[key]; ok {
			a, b := g.root(id), g.root(prior)
			if a != b {
				g.parent[max(a, b)] = min(a, b)
			}
		} else {
			g.seen[key] = id
		}
	}
	return id
}

func positionIdentity(p *chess.Position) string {
	fields := strings.Fields(p.String())[:4]
	fields[3] = "-"
	if square := p.LegalEnPassantSquare(); square != chess.NoSquare {
		fields[3] = square.String()
	}
	return strings.Join(fields, " ")
}

func sampleFromGame(game *chess.Game, plies int) openingSample {
	var s openingSample
	positions := game.Positions()
	for i, move := range game.Moves() {
		if i == plies {
			break
		}
		s.moves = append(s.moves, move.String())
	}
	for i := familyPly; i <= len(s.moves); i++ {
		s.keys = append(s.keys, positionIdentity(positions[i]))
	}
	return s
}

func forPGN(r io.Reader, game func(*chess.Game) error) error {
	s := chess.NewScanner(r, chess.WithExpandVariations())
	for {
		g, err := s.ParseNext()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := game(g); err != nil {
			return err
		}
	}
}

type familyExclusions struct {
	Sources     int      `json:"sources"`
	Histories   int      `json:"histories"`
	Positions   int      `json:"positions"`
	Problems    []string `json:"problems"`
	FileListSHA string   `json:"file_list_sha256"`
}

func openingExclusions(graph *familyGraph, plies int) (map[string]bool, map[string]bool, familyExclusions, error) {
	families, positions := map[string]bool{}, map[string]bool{}
	var report familyExclusions
	paths, err := exec.Command("git", "ls-files", "-z", "--", "*.pgn", "*.json", "tools/benchmark/openings-*.txt").Output()
	if err != nil {
		return nil, nil, report, err
	}
	var covered []string
	visitGame := func(g *chess.Game) error {
		pp := g.Positions()
		for i, p := range pp {
			if i != 0 || p.String() != chess.StartingPosition().String() {
				positions[positionIdentity(p)] = true
			}
		}
		if len(pp) > familyPly && pp[0].String() == chess.StartingPosition().String() {
			families[graph.add(sampleFromGame(g, plies))] = true
			report.Histories++
		}
		return nil
	}
	for _, path := range strings.Split(string(paths), "\x00") {
		if path == "" || !strings.HasPrefix(path, "tools/") || strings.Contains(path, "/v2-stage-2/") {
			continue
		}
		info, err := os.Stat(path)
		if err != nil {
			return nil, nil, report, err
		}
		if info.Size() > 32<<20 {
			report.Problems = append(report.Problems, path+": exceeds 32 MiB exclusion input limit")
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, nil, report, err
		}
		switch filepath.Ext(path) {
		case ".pgn":
			if err := forPGN(bytes.NewReader(data), visitGame); err != nil {
				report.Problems = append(report.Problems, path+": "+err.Error())
			}
		case ".txt":
			for _, line := range strings.Split(string(data), "\n") {
				if substr, _, _ := strings.Cut(line, "#"); strings.TrimSpace(substr) != "" {
					if err := visitOpeningCommand("position startpos moves "+substr, visitGame); err != nil {
						return nil, nil, report, fmt.Errorf("%s: %w", path, err)
					}
				}
			}
		case ".json":
			if !bytes.Contains(data, []byte("startpos")) && !bytes.Contains(data, []byte("FEN")) &&
				!bytes.Contains(data, []byte("fen")) {
				continue
			}
			if err := visitWitnessJSON(data, positions, visitGame); err != nil {
				report.Problems = append(report.Problems, path+": "+err.Error())
			}
		}
		covered = append(covered, fmt.Sprintf("%s %s\n", hash(data).SHA, path))
	}
	report.Sources, report.Positions = len(covered), len(positions)
	report.FileListSHA = hash([]byte(strings.Join(covered, ""))).SHA
	return families, positions, report, nil
}

func visitOpeningCommand(command string, visit func(*chess.Game) error) error {
	g, err := probeGame(probeCase{Position: command})
	if err != nil {
		return err
	}
	return visit(g)
}

func visitWitnessJSON(data []byte, positions map[string]bool, visit func(*chess.Game) error) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	for {
		token, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		s, ok := token.(string)
		if !ok {
			continue
		}
		if strings.HasPrefix(s, "position startpos moves ") {
			if err := visitOpeningCommand(s, visit); err != nil {
				return err
			}
			continue
		}
		raw := strings.TrimPrefix(s, "position fen ")
		parts := strings.Fields(raw)
		if len(parts) < 4 || strings.Count(parts[0], "/") != 7 || (parts[1] != "w" && parts[1] != "b") {
			continue
		}
		if len(parts) == 4 {
			parts = append(parts, "0", "1")
		}
		if len(parts) >= 6 {
			option, err := chess.FEN(strings.Join(parts[:6], " "))
			if err != nil {
				return err
			}
			positions[positionIdentity(chess.NewGame(option).Position())] = true
		}
	}
}

type openingAudit struct {
	SourceSHA     string             `json:"source_sha256"`
	StartPlies    int                `json:"start_plies"`
	Seed          uint64             `json:"development_seed"`
	SourceRows    int                `json:"rows"`
	RejectedRows  int                `json:"rejected_rows"`
	FirstMove     map[string]int     `json:"source_first_move"`
	RawFamilies   int                `json:"raw_four_ply_families"`
	Components    int                `json:"transposition_components"`
	Eligible      int                `json:"eligible_families"`
	EligibleFirst map[string]int     `json:"eligible_first_move"`
	Exclusions    familyExclusions   `json:"exclusions"`
	Cohorts       map[string]int     `json:"development_allocations"`
	CohortSHA     map[string]string  `json:"development_schedule_sha256"`
	FirstFilter   []string           `json:"first_move_filter,omitempty"`
	OracleSHA     string             `json:"independent_oracle_sha256,omitempty"`
	OracleStarts  int                `json:"independently_replayed_starts,omitempty"`
	Final         *openingCommitment `json:"final_commitment,omitempty"`
}

type openingCommitment struct {
	Families   int    `json:"families"`
	PlainSHA   string `json:"schedule_sha256"`
	SealedSHA  string `json:"sealed_file_sha256"`
	Encryption string `json:"encryption"`
}

func sealOpeningHoldout(out, keyPath string, unused []string, verify func([]string) error) (*openingCommitment, error) {
	const finalFamilies = 192
	if len(unused) < finalFamilies {
		return nil, fmt.Errorf("need %d final families after development allocation, have %d", finalFamilies, len(unused))
	}
	var seedBytes [16]byte
	cryptorand.Read(seedBytes[:])
	seed := binary.LittleEndian.Uint64(seedBytes[:8])
	stream := binary.LittleEndian.Uint64(seedBytes[8:])
	rng := rand.New(rand.NewPCG(seed, stream))
	indices := rng.Perm(len(unused))
	picked := make([]string, finalFamilies)
	for i, idx := range indices[:finalFamilies] {
		picked[i] = unused[idx]
	}
	if err := verify(picked); err != nil {
		return nil, fmt.Errorf("final schedule failed independent ancestry validation: %w", err)
	}
	data, err := json.Marshal(struct {
		PairSeed uint64   `json:"pair_seed"`
		Openings []string `json:"openings"`
	}{rng.Uint64(), picked})
	if err != nil {
		return nil, err
	}
	file, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, err
	}
	var key [32]byte
	cryptorand.Read(key[:])
	_, err = file.Write(key[:])
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	sealed := aead.Seal(nil, nil, data, []byte("Pandafish v2 Stage 6 opening schedule"))
	if err := os.WriteFile(filepath.Join(out, "final-schedule.sealed"), sealed, 0600); err != nil {
		return nil, err
	}
	return &openingCommitment{finalFamilies, hash(data).SHA, hash(sealed).SHA, "AES-256-GCM with prefixed nonce"}, nil
}

func auditOpeningHistories(o *rulesoracle.Oracle, sequences []string) error {
	cache := map[string]rulesoracle.Position{}
	for i, line := range sequences {
		var prefix string
		for _, move := range strings.Fields(line) {
			p, ok := cache[prefix]
			if !ok {
				var err error
				p, err = o.Inspect("position startpos moves"+prefix, 1)
				if err != nil {
					return fmt.Errorf("opening %d: %w", i+1, err)
				}
				cache[prefix] = p
			}
			if _, ok := p.Moves[move]; !ok {
				return fmt.Errorf("opening %d has illegal ancestry", i+1)
			}
			prefix += " " + move
		}
		p, err := o.Inspect("position startpos moves"+prefix, 1)
		if err != nil || len(p.Moves) == 0 {
			return fmt.Errorf("opening %d is terminal or the oracle failed: %v", i+1, err)
		}
		g, err := probeGame(probeCase{Position: "position startpos moves" + prefix})
		if err != nil || positionIdentity(g.Position()) != strings.Join(strings.Fields(p.FEN)[:4], " ") {
			return fmt.Errorf("opening %d differs from the independent position", i+1)
		}
	}
	return nil
}

func forOpeningSource(path string, visit func(*chess.Game) error) error {
	if strings.HasSuffix(path, ".zip") {
		z, err := zip.OpenReader(path)
		if err != nil {
			return err
		}
		defer z.Close()
		if len(z.File) != 1 || z.File[0].Name != "8moves_v3.pgn" && z.File[0].Name != "2moves_v2.pgn" ||
			z.File[0].UncompressedSize64 > 16<<20 {
			return fmt.Errorf("unexpected Stockfish archive layout")
		}
		r, err := z.File[0].Open()
		if err != nil {
			return err
		}
		defer r.Close()
		return forPGN(r, visit)
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(io.LimitReader(gz, 16<<20))
	sections := map[string]bool{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		name := filepath.Base(h.Name)
		if len(name) != 5 || name[0] < 'a' || name[0] > 'e' || !strings.HasSuffix(name, ".tsv") {
			continue
		}
		if sections[name] || h.Size > 2<<20 {
			return fmt.Errorf("invalid Lichess opening section %s", name)
		}
		sections[name] = true
		lines := bufio.NewScanner(tr)
		if !lines.Scan() || lines.Text() != "eco\tname\tpgn" {
			return fmt.Errorf("invalid Lichess TSV header")
		}
		for lines.Scan() {
			fields := strings.Split(lines.Text(), "\t")
			if len(fields) != 3 {
				return fmt.Errorf("malformed Lichess TSV row")
			}
			pgn := "[Result \"*\"]\n\n" + fields[2] + " *\n"
			if err := forPGN(strings.NewReader(pgn), visit); err != nil {
				return fmt.Errorf("%s: %w", fields[1], err)
			}
		}
		if err := lines.Err(); err != nil {
			return err
		}
	}
	if len(sections) != 5 {
		return fmt.Errorf("missing Lichess opening sections")
	}
	return nil
}

func allocateOpenings(args []string) error {
	fs := flag.NewFlagSet("opening-families", flag.ContinueOnError)
	archive := fs.String("archive", "", "CC0 Stockfish PGN zip or Lichess opening TSV tar.gz")
	sha := fs.String("sha256", "", "Pinned archive digest")
	out := fs.String("out", "", "New development allocation directory")
	seed := fs.Uint64("seed", 0, "Public development allocation seed")
	plies := fs.Int("plies", 16, "Plies from standard start per scheduled position")
	sealKey := fs.String("seal-final-key", "", "Create an owner-local key file and seal the 192-family final schedule")
	oracle := fs.String("stockfish", "", "Independent Stockfish executable")
	oracleSHA := fs.String("stockfish-sha256", "", "Pinned independent Stockfish SHA-256")
	var cohorts, firstMoves, consumed pathFlags
	fs.Var(&cohorts, "cohort", "Development cohort in name=count form")
	fs.Var(&firstMoves, "first-move", "Include this first move among playable source starts")
	fs.Var(&consumed, "consumed", "Additional consumed UCI opening histories")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *archive == "" || *sha == "" || *out == "" || *plies < familyPly || *plies > 16 || fs.NArg() != 0 {
		return fmt.Errorf("specify pinned opening archive, output directory, and 4..16 starting plies")
	}
	if (*oracle == "") != (*oracleSHA == "") || *sealKey != "" && *oracle == "" {
		return fmt.Errorf("sealing requires the pinned independent replay executable")
	}
	got, err := probeDigest(*archive)
	if err != nil || got != *sha {
		return fmt.Errorf("archive digest %q does not match %q: %v", got, *sha, err)
	}
	graph := newFamilyGraph()
	families, excludedPositions, exclusions, err := openingExclusions(graph, *plies)
	if err != nil {
		return err
	}
	report := openingAudit{
		SourceSHA: got, StartPlies: *plies, Seed: *seed,
		FirstMove: map[string]int{}, EligibleFirst: map[string]int{},
		Exclusions: exclusions, Cohorts: map[string]int{}, CohortSHA: map[string]string{}, FirstFilter: firstMoves,
	}
	for _, path := range consumed {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		report.Exclusions.FileListSHA = hash([]byte(report.Exclusions.FileListSHA + "\n" + hash(data).SHA)).SHA
		report.Exclusions.Sources++
		for _, line := range strings.Split(string(data), "\n") {
			line, _, _ := strings.Cut(line, "#")
			if strings.TrimSpace(line) == "" {
				continue
			}
			err := visitOpeningCommand("position startpos moves "+line, func(g *chess.Game) error {
				for i, p := range g.Positions() {
					if i >= familyPly {
						excludedPositions[positionIdentity(p)] = true
					}
				}
				if len(g.Moves()) >= familyPly {
					families[graph.add(sampleFromGame(g, *plies))] = true
					report.Exclusions.Histories++
				}
				return nil
			})
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
		report.Exclusions.Positions = len(excludedPositions)
	}
	type entry struct {
		id     string
		sample openingSample
	}
	var samples []entry
	raw := map[string]bool{}
	err = forOpeningSource(*archive, func(g *chess.Game) error {
		report.SourceRows++
		if len(g.Moves()) < *plies || g.Positions()[0].String() != chess.StartingPosition().String() {
			report.RejectedRows++
			return nil
		}
		s := sampleFromGame(g, *plies)
		id := graph.add(s)
		raw[id] = true
		report.FirstMove[s.moves[0]]++
		for _, key := range s.keys {
			if excludedPositions[key] {
				families[id] = true
			}
		}
		samples = append(samples, entry{id, s})
		return nil
	})
	if err != nil {
		return err
	}
	excluded := map[string]bool{}
	for id := range families {
		excluded[graph.root(id)] = true
	}
	groups := map[string][][]string{}
	components := map[string]bool{}
	for _, e := range samples {
		root := graph.root(e.id)
		components[root] = true
		if len(firstMoves) == 0 || slices.Contains(firstMoves, e.sample.moves[0]) {
			groups[root] = append(groups[root], e.sample.moves)
		}
	}
	report.RawFamilies, report.Components = len(raw), len(components)
	ready := make([]string, 0, len(groups))
	for root := range groups {
		if !excluded[root] {
			ready = append(ready, root)
		}
	}
	sort.Strings(ready)
	report.Eligible = len(ready)
	rng := rand.New(rand.NewPCG(*seed, 1))
	rng.Shuffle(len(ready), func(i, j int) { ready[i], ready[j] = ready[j], ready[i] })
	sequences := make([]string, len(ready))
	for i, root := range ready {
		choices := groups[root]
		pick := choices[rng.IntN(len(choices))]
		report.EligibleFirst[pick[0]]++
		sequences[i] = strings.Join(pick, " ")
	}
	need := 0
	var names []string
	for _, cohort := range cohorts {
		name, count, found := strings.Cut(cohort, "=")
		n, err := strconv.Atoi(count)
		if !found || err != nil || n < 1 || n > 4096 || !filepath.IsLocal(name) || filepath.Base(name) != name ||
			strings.Contains(name, "final") || slices.Contains(names, name) {
			return fmt.Errorf("invalid development cohort %q", cohort)
		}
		names = append(names, name)
		report.Cohorts[name] = n
		need += n
	}
	if err = os.Mkdir(*out, 0700); err != nil {
		return err
	}
	total := need
	if *sealKey != "" {
		total += 192
	}
	if total <= len(sequences) {
		verify := func([]string) error { return nil }
		var independent *rulesoracle.Oracle
		if *oracle != "" {
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			defer cancel()
			independent, err = rulesoracle.Open(ctx, *oracle, *oracleSHA)
			if err != nil {
				return err
			}
			defer func() {
				if independent != nil {
					_ = independent.Close()
				}
			}()
			verify = func(s []string) error { return auditOpeningHistories(independent, s) }
			if err := verify(sequences[:need]); err != nil {
				return err
			}
			report.OracleSHA, report.OracleStarts = *oracleSHA, need
		}
		cursor := 0
		for _, name := range names {
			n := report.Cohorts[name]
			data := []byte(strings.Join(sequences[cursor:cursor+n], "\n") + "\n")
			if err := os.WriteFile(filepath.Join(*out, name+".txt"), data, 0600); err != nil {
				return err
			}
			report.CohortSHA[name] = hash(data).SHA
			cursor += n
		}
		if *sealKey != "" {
			if len(report.Exclusions.Problems) != 0 {
				return fmt.Errorf("resolve historical exclusion gaps before sealing the schedule")
			}
			report.Final, err = sealOpeningHoldout(*out, *sealKey, sequences[cursor:], verify)
			if err != nil {
				return err
			}
			report.OracleStarts += report.Final.Families
		}
		if independent != nil {
			err = independent.Close()
			independent = nil
			if err != nil {
				return err
			}
		}
	}
	if err = writeNewJSON(filepath.Join(*out, "opening-audit.json"), report); err != nil {
		return err
	}
	fmt.Printf("%d source starts, %d raw families, %d components, %d eligible families, %d historical exclusion gaps\n",
		report.SourceRows, report.RawFamilies, report.Components, report.Eligible, len(report.Exclusions.Problems))
	if total > len(sequences) {
		return fmt.Errorf("need %d independent families, have %d", total, len(sequences))
	}
	return nil
}
