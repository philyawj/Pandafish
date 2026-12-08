package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/corentings/chess/v2"
	"github.com/philyawj/Pandafish/internal/rulesoracle"
)

type replayMaterial struct {
	pieces      [2]map[byte]int
	dark, light int
}

func readReplayMaterial(fenBoard string) replayMaterial {
	m := replayMaterial{pieces: [2]map[byte]int{{}, {}}}
	for rank, row := range strings.Split(fenBoard, "/") {
		file := 0
		for i := range len(row) {
			piece := row[i]
			if piece >= '1' && piece <= '8' {
				file += int(piece - '0')
				continue
			}
			side := 1
			if piece >= 'A' && piece <= 'Z' {
				side, piece = 0, piece+'a'-'A'
			}
			m.pieces[side][piece]++
			if piece == 'b' {
				if (rank+file)%2 == 0 {
					m.light++
				} else {
					m.dark++
				}
			}
			file++
		}
	}
	return m
}

func (m replayMaterial) unableToMate(side int) bool {
	own, other := m.pieces[side], m.pieces[1-side]
	minors := own['b'] + own['n']
	switch {
	case own['q']+own['r']+own['p'] != 0:
		return false
	case minors == 0:
		return true
	case own['n'] == 1 && minors == 1:
		return other['r']+other['p']+other['n']+other['b'] == 0
	case own['n'] == 0:
		return (m.dark == 0 || m.light == 0) && other['q']+other['r']+other['p']+other['n'] == 0
	}
	return false
}

func replayEnding(p rulesoracle.Position, occurrences int) (result, cause string) {
	fen := strings.Fields(p.FEN)
	active := 0
	if fen[1] == "b" {
		active = 1
	}
	if len(p.Moves) == 0 {
		if p.Checked {
			return winFor(1 - active), "Checkmate"
		}
		return "1/2-1/2", "Stalemate"
	}
	m := readReplayMaterial(fen[0])
	switch halfmove, _ := strconv.Atoi(fen[4]); {
	case m.unableToMate(0) && m.unableToMate(1):
		return "1/2-1/2", "InsufficientMaterial"
	case halfmove >= 150:
		return "1/2-1/2", "SeventyFiveMoveRule"
	case occurrences >= 5:
		return "1/2-1/2", "FivefoldRepetition"
	case occurrences >= 3:
		return "1/2-1/2", "ThreefoldRepetition"
	case halfmove >= 100:
		return "1/2-1/2", "FiftyMoveRule"
	}
	return "*", ""
}

func winFor(side int) string {
	if side == 0 {
		return "1-0"
	}
	return "0-1"
}

func replayPosition(o *rulesoracle.Oracle, history []string) (rulesoracle.Position, error) {
	return o.Inspect("position startpos moves "+strings.Join(history, " "), 1)
}

func auditIncrementGame(o *rulesoracle.Oracle, g incrementGame, trace string, opening []string, profile clockProfile) error {
	f, err := os.Open(trace)
	if err != nil {
		return err
	}
	defer f.Close()
	decoder := json.NewDecoder(f)
	for ply, turn := range g.Turns {
		var recorded clockTurn
		if err := decoder.Decode(&recorded); err != nil || recorded != turn {
			return fmt.Errorf("trace mismatch on turn %d: %v", ply+1, err)
		}
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return fmt.Errorf("trace has trailing records: %v", err)
	}
	positions := map[string]int{}
	history := make([]string, 0, len(opening)+len(g.Turns))
	inspect := func() (rulesoracle.Position, string, string, error) {
		p, err := replayPosition(o, history)
		if err != nil {
			return p, "", "", err
		}
		key := strings.Join(strings.Fields(p.FEN)[:4], " ")
		positions[key]++
		result, ending := replayEnding(p, positions[key])
		return p, result, ending, nil
	}
	p, result, ending, err := inspect()
	if err != nil {
		return err
	}
	for _, move := range opening {
		if _, legal := p.Moves[move]; !legal || result != "*" {
			return fmt.Errorf("invalid opening move %s at %q", move, p.FEN)
		}
		history = append(history, move)
		p, result, ending, err = inspect()
		if err != nil {
			return err
		}
	}
	base := time.Duration(profile.BaseMS) * time.Millisecond
	clocks := [2]time.Duration{base, base}
	for _, turn := range g.Turns {
		side := len(history) % 2
		if result != "*" || side != turn.Side || turn.Elapsed < 0 || len(history) >= profile.MaxPlies ||
			clocks != turn.Before || turn.Command != clockCommand(clocks, profile.IncrementMS) {
			return fmt.Errorf("invalid clock or move transaction at ply %d", len(history)+1)
		}
		next := clocks
		next[side] -= turn.Elapsed
		fault := turn.Fault
		moveFields := strings.Fields(turn.Response)
		_, legal := p.Moves[turn.Move]
		if fault == "" || fault == "illegal move" {
			if len(moveFields) < 2 || moveFields[0] != "bestmove" || moveFields[1] != turn.Move {
				return fmt.Errorf("move disagrees with raw bestmove at ply %d", len(history)+1)
			}
		}
		switch fault {
		case "":
			if !legal || next[side] <= 0 {
				return fmt.Errorf("accepted illegal or late move %q at ply %d", turn.Move, len(history)+1)
			}
			next[side] += time.Duration(profile.IncrementMS) * time.Millisecond
		case "flag":
			if next[side] > 0 {
				return fmt.Errorf("early flag at ply %d", len(history)+1)
			}
		case "illegal move":
			if legal || next[side] <= 0 {
				return fmt.Errorf("incorrect illegal move finding %q", turn.Move)
			}
		case "crash", "protocol":
			if turn.Detail == "" {
				return fmt.Errorf("missing %s evidence", fault)
			}
		default:
			return fmt.Errorf("unknown clock outcome %q", fault)
		}
		next[side] = max(next[side], 0)
		if next != turn.After {
			return fmt.Errorf("clock accounting differs at ply %d", len(history)+1)
		}
		clocks = next
		if fault != "" {
			result, ending = winFor(1-side), fault
			if fault == "flag" && readReplayMaterial(strings.Fields(p.FEN)[0]).unableToMate(1-side) {
				result, ending = "1/2-1/2", "flag with insufficient mating material"
			}
			continue
		}
		history = append(history, turn.Move)
		p, result, ending, err = inspect()
		if err != nil {
			return err
		}
	}
	fen, wantFEN := strings.Fields(g.FinalFEN), strings.Fields(p.FEN)
	if len(fen) != 6 {
		return fmt.Errorf("missing final FEN")
	}
	if wantFEN[3] == "-" && fen[3] != "-" {
		// Pandafish stores a raw double-push target even if nobody can take.
		last := ""
		if len(history) != 0 {
			last = history[len(history)-1]
		}
		if len(last) == 4 && last[0] == last[2] &&
			(last[1] == '2' && last[3] == '4' && fen[3] == string([]byte{last[0], '3'}) ||
				last[1] == '7' && last[3] == '5' && fen[3] == string([]byte{last[0], '6'})) {
			fen[3] = "-"
		}
	}
	if !slices.Equal(fen, wantFEN) || g.Result != result || g.Ending != ending {
		return fmt.Errorf("ending got %s %s %q, replay %s %s %q", g.Result, g.Ending, g.FinalFEN, result, ending, p.FEN)
	}
	// Stockfish validated the entire UCI history above. Check that the PGN
	// represents that history rather than allowing the PGN parser to decide
	// which moves or outcomes the oracle sees.
	opt, err := chess.PGN(strings.NewReader(g.PGN))
	if err != nil {
		return err
	}
	pgn := chess.NewGame(opt)
	var pgnMoves []string
	for _, move := range pgn.Moves() {
		pgnMoves = append(pgnMoves, move.String())
	}
	if pgn.Outcome().String() != result || !slices.Equal(history, pgnMoves) ||
		pgn.GetTagPair("Termination") != ending {
		return fmt.Errorf("PGN disagrees with independently verified game")
	}
	return nil
}

type replayAudit struct {
	ManifestSHA string          `json:"manifest_sha256"`
	OracleSHA   string          `json:"oracle_sha256"`
	Attempts    map[int]string  `json:"attempts"`
	Complete    bool            `json:"complete"`
	Report      incrementReport `json:"report"`
}

func incrementAuditCommand(args []string) error {
	flags := flag.NewFlagSet("increment-audit", flag.ContinueOnError)
	dir := flags.String("dir", "", "Run directory")
	oracle := flags.String("stockfish", "", "Pinned Stockfish executable")
	pin := flags.String("stockfish-sha256", "", "Expected oracle digest")
	wall := flags.Duration("wall", 0, "Independent replay watchdog")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *dir == "" || *oracle == "" || *pin == "" || *wall <= 0 || flags.NArg() != 0 {
		return fmt.Errorf("specify the run directory, Stockfish path and digest, and a positive replay watchdog")
	}
	abs, err := filepath.Abs(*dir)
	if err != nil {
		return err
	}
	lock, err := lockRun(filepath.Join(abs, "run.lock"))
	if err != nil {
		return err
	}
	defer lock.Close()
	j, err := loadJournal(abs)
	if err != nil {
		return err
	}
	_, report, err := j.progress()
	if err != nil {
		return err
	}
	seen := map[int]bool{}
	for _, pair := range report.Pairs {
		var saved completePair
		if err := readRunJSON(j.path("pair", pair.Pair), &saved); err != nil || saved != pair {
			return fmt.Errorf("pair %d checkpoint differs: %v", pair.Pair, err)
		}
		for _, id := range pair.AttemptID {
			seen[id] = true
		}
	}
	if len(seen) == 0 {
		return fmt.Errorf("no complete pairs")
	}
	ctx, cancel := context.WithTimeout(context.Background(), *wall)
	defer cancel()
	o, err := rulesoracle.Open(ctx, *oracle, *pin)
	if err != nil {
		return err
	}
	audit := replayAudit{ManifestSHA: j.hash, OracleSHA: *pin, Report: report, Attempts: map[int]string{}}
	failures := 0
	for _, a := range j.attempts {
		if !seen[a.start.ID] {
			continue
		}
		ending := "pass"
		if err := auditIncrementGame(o, a.result.Game, j.tracePath(a.start.ID),
			j.manifest.Schedule[a.start.Pair-1].Opening, j.manifest.Profile); err != nil {
			ending = err.Error()
			failures++
		}
		audit.Attempts[a.start.ID] = ending
		if ctx.Err() != nil {
			break
		}
	}
	closeErr := o.Close()
	audit.Complete = len(audit.Attempts) == len(seen) && failures == 0 && closeErr == nil &&
		len(report.Pairs) == report.Planned
	path := filepath.Join(abs, fmt.Sprintf("replay-%d.json", time.Now().UnixNano()))
	if err := writeRunJSON(path, audit); err != nil {
		return err
	}
	if !audit.Complete {
		return fmt.Errorf("audit incomplete or failed (%d failures, oracle exit %v): %s", failures, closeErr, path)
	}
	fmt.Printf("Independently audited %d games in %d complete pairs\n", len(seen), len(report.Pairs))
	return nil
}
