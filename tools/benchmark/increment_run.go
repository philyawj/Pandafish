package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/corentings/chess/v2"
)

type scheduledPair struct {
	ID         int      `json:"id"`
	Opening    []string `json:"opening"`
	WhiteFirst bool     `json:"candidate_white_first"`
}

type runLimits struct {
	Starts int           `json:"starts"`
	Wall   time.Duration `json:"wall_ns"`
	CPU    time.Duration `json:"cpu_ns"`
	Game   time.Duration `json:"game_watchdog_ns"`
}

type incrementManifest struct {
	Schema      int             `json:"schema"`
	Created     time.Time       `json:"created_utc"`
	Machine     string          `json:"machine"`
	Hostname    string          `json:"hostname"`
	Platform    string          `json:"platform"`
	GoVersion   string          `json:"go_version"`
	RunnerSHA   string          `json:"runner_sha256"`
	OpeningSHA  string          `json:"openings_sha256"`
	Seed        uint64          `json:"schedule_seed"`
	Profile     clockProfile    `json:"clock"`
	Limits      runLimits       `json:"limits"`
	Actors      [2]identity     `json:"actors"` // Candidate, reference.
	Executables [2]string       `json:"executables"`
	Schedule    []scheduledPair `json:"schedule"`
}

type attemptStart struct {
	ID             int           `json:"id"`
	Pair           int           `json:"pair"`
	Epoch          int           `json:"epoch"`
	CandidateWhite bool          `json:"candidate_white"`
	ManifestSHA    string        `json:"manifest_sha256"`
	Started        time.Time     `json:"started_utc"`
	CPUReserve     time.Duration `json:"cpu_reserve_ns"`
	WallReserve    time.Duration `json:"wall_reserve_ns"`
}

type attemptResult struct {
	Start    attemptStart  `json:"start"`
	Game     incrementGame `json:"game"`
	CPU      time.Duration `json:"cpu_ns"`
	Wall     time.Duration `json:"wall_ns"`
	TraceSHA string        `json:"trace_sha256"`
}

type completePair struct {
	Pair      int    `json:"pair"`
	AttemptID [2]int `json:"attempt_ids_black_white"`
}

type incrementReport struct {
	Starts   int             `json:"starts"`
	CPU      time.Duration   `json:"charged_cpu_ns"`
	Wall     time.Duration   `json:"charged_wall_ns"`
	Planned  int             `json:"planned_pairs"`
	Pairs    []completePair  `json:"complete_pairs"`
	Wins     int             `json:"wins"`
	Draws    int             `json:"draws"`
	Losses   int             `json:"losses"`
	Faults   int             `json:"faults"`
	Excluded int             `json:"excluded_attempts"`
	Stats    pairStatistics  `json:"statistics"`
	Timing   incrementTiming `json:"timing"`
}

type incrementTiming struct {
	GameMedian  time.Duration `json:"game_median_ns"`
	GameP95     time.Duration `json:"game_p95_ns"`
	GameMax     time.Duration `json:"game_max_ns"`
	MoveP95     time.Duration `json:"move_p95_ns"`
	MoveP99     time.Duration `json:"move_p99_ns"`
	MoveMax     time.Duration `json:"move_max_ns"`
	MinMargin   time.Duration `json:"minimum_pre_increment_margin_ns"`
	RSSPeakKiB  int           `json:"peak_sampled_rss_kib"`
	RSSSamples  int           `json:"rss_sample_count"`
	RSSMissing  int           `json:"games_missing_rss"`
	ForcedExits int           `json:"forced_exits"`
}

func durationQuantile(sorted []time.Duration, q float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	return sorted[int(math.Ceil(q*float64(len(sorted))))-1]
}

type attempt struct {
	start      attemptStart
	result     *attemptResult
	reconciled bool
}

type recoveredAttempt struct {
	Start       attemptStart `json:"start"`
	Reason      string       `json:"reason"`
	Evidence    []byte       `json:"evidence"`
	EvidenceSHA string       `json:"evidence_sha256"`
}

type runJournal struct {
	dir      string
	manifest incrementManifest
	hash     string
	attempts []attempt
	report   incrementReport
}

func pairedSchedule(openings [][]string, seed uint64) []scheduledPair {
	rng := rand.New(rand.NewPCG(seed, 0))
	order := rng.Perm(len(openings))
	pairs := make([]scheduledPair, len(order))
	for i, idx := range order {
		pairs[i] = scheduledPair{i + 1, openings[idx], (uint64(i)+seed)%2 == 0}
	}
	return pairs
}

// Files are made visible only after their content has been synced. Syncing the
// directory also makes the start charge durable before child launch.
func writeRunJSON(path string, value any) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".increment-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = json.NewEncoder(f).Encode(value); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return err
	}
	return syncRunDir(dir)
}

func syncRunDir(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func readRunJSON(path string, dst any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s: trailing JSON", path)
	}
	return nil
}

func (j *runJournal) path(kind string, id int) string {
	return filepath.Join(j.dir, fmt.Sprintf("%s-%06d.json", kind, id))
}

func (j *runJournal) tracePath(id int) string {
	return filepath.Join(j.dir, fmt.Sprintf("trace-%06d.jsonl", id))
}

func validateIncrementManifest(m incrementManifest) error {
	if m.Schema != 1 || m.Hostname == "" || m.Machine == "" || len(m.Schedule) == 0 ||
		m.Limits.Starts < 2*len(m.Schedule) || m.Limits.Wall <= 0 || m.Limits.CPU <= 0 ||
		m.Limits.Game < time.Second || m.Limits.Game > 30*time.Minute {
		return fmt.Errorf("invalid increment manifest settings")
	}
	c := m.Profile
	if c.BaseMS <= 0 || c.BaseMS > 600_000 || c.IncrementMS < 0 || c.IncrementMS > 60_000 ||
		c.MaxPlies < 10 || c.MaxPlies > 2000 || c.RSSMS < 0 || c.RSSMS > 10000 || c.RSSMS > 0 && c.RSSMS < 250 {
		return fmt.Errorf("invalid increment clock or watchdog plies")
	}
	keys := map[string]bool{}
	for i, pair := range m.Schedule {
		if pair.ID != i+1 || len(pair.Opening) >= c.MaxPlies || pair.WhiteFirst != ((uint64(i)+m.Seed)%2 == 0) {
			return fmt.Errorf("invalid scheduled pair %d", pair.ID)
		}
		g, err := newGame(pair.Opening)
		if err != nil {
			return err
		}
		claimCurrentDraw(g)
		key := g.Position().String()
		fields := strings.Fields(key)
		fields[3] = "-"
		if sq := g.Position().LegalEnPassantSquare(); sq != chess.NoSquare {
			fields[3] = sq.String()
		}
		key = strings.Join(fields[:4], " ")
		if g.Outcome().String() != "*" || keys[key] {
			return fmt.Errorf("terminal or duplicate opening for pair %d", pair.ID)
		}
		keys[key] = true
	}
	for _, file := range m.Executables {
		if !filepath.IsLocal(file) {
			return fmt.Errorf("invalid executable path in manifest")
		}
	}
	return nil
}

func loadJournal(dir string) (*runJournal, error) {
	j := &runJournal{dir: dir}
	manifest := filepath.Join(dir, "manifest.json")
	var err error
	if j.hash, err = digest(manifest); err != nil {
		return nil, err
	}
	var seal string
	if err = readRunJSON(filepath.Join(dir, "manifest-sha256.json"), &seal); err != nil {
		return nil, err
	}
	if seal != j.hash {
		return nil, fmt.Errorf("manifest digest changed")
	}
	if err = readRunJSON(manifest, &j.manifest); err != nil {
		return nil, err
	}
	if err = validateIncrementManifest(j.manifest); err != nil {
		return nil, err
	}
	starts, err := filepath.Glob(filepath.Join(dir, "start-*.json"))
	if err != nil {
		return nil, err
	}
	results, err := filepath.Glob(filepath.Join(dir, "result-*.json"))
	if err != nil {
		return nil, err
	}
	if len(starts) > j.manifest.Limits.Starts {
		return nil, fmt.Errorf("start budget violated")
	}
	remainingResults := len(results)
	recoveries, err := filepath.Glob(filepath.Join(dir, "recovery-*.json"))
	if err != nil {
		return nil, err
	}
	remainingRecoveries := len(recoveries)
	for i, file := range starts {
		id := i + 1
		if file != j.path("start", id) {
			return nil, fmt.Errorf("noncontiguous start ledger at %s", file)
		}
		var a attempt
		if err := readRunJSON(file, &a.start); err != nil {
			return nil, err
		}
		if a.start.ID != id || a.start.Pair < 1 || a.start.Pair > len(j.manifest.Schedule) ||
			a.start.Epoch < 1 || a.start.ManifestSHA != j.hash || a.start.Started.IsZero() ||
			a.start.WallReserve != j.manifest.Limits.Game+time.Second ||
			a.start.CPUReserve != 3*a.start.WallReserve {
			return nil, fmt.Errorf("invalid start record %d", id)
		}
		r := new(attemptResult)
		if err := readRunJSON(j.path("result", id), r); err == nil {
			if !reflect.DeepEqual(a.start, r.Start) || r.CPU < 0 || r.Wall < 0 {
				return nil, fmt.Errorf("invalid result record %d", id)
			}
			traceSHA, err := digest(j.tracePath(id))
			if err != nil || traceSHA != r.TraceSHA {
				return nil, fmt.Errorf("trace digest differs for start %d: %v", id, err)
			}
			a.result = r
			remainingResults--
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		var recovery recoveredAttempt
		if err := readRunJSON(j.path("recovery", id), &recovery); err == nil {
			if a.result != nil || !reflect.DeepEqual(recovery.Start, a.start) || strings.TrimSpace(recovery.Reason) == "" ||
				len(recovery.Evidence) == 0 || len(recovery.Evidence) > 1<<20 ||
				fmt.Sprintf("%x", sha256.Sum256(recovery.Evidence)) != recovery.EvidenceSHA {
				return nil, fmt.Errorf("invalid recovery record for start %d", id)
			}
			a.reconciled = true
			remainingRecoveries--
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		j.attempts = append(j.attempts, a)
	}
	if remainingResults != 0 || remainingRecoveries != 0 {
		return nil, fmt.Errorf("orphan result or recovery files in ledger")
	}
	return j, nil
}

type pairProgress struct {
	epoch   int
	colors  [2]int // Attempt IDs for candidate black/white (zero if absent).
	retry   bool
	blocked error
}

func colorIndex(white bool) int {
	if white {
		return 1
	}
	return 0
}

func (j *runJournal) progress() ([]pairProgress, incrementReport, error) {
	r := incrementReport{Starts: len(j.attempts), Planned: len(j.manifest.Schedule)}
	pairs := make([]pairProgress, r.Planned)
	for i := range pairs {
		pairs[i].epoch = 1
	}
	priorPair := 1
	for _, a := range j.attempts {
		s := a.start
		p := &pairs[s.Pair-1]
		if s.Pair != priorPair {
			if s.Pair != priorPair+1 || slices.Contains(pairs[priorPair-1].colors[:], 0) {
				return pairs, r, fmt.Errorf("start %d advances past an incomplete pair", s.ID)
			}
			priorPair = s.Pair
		}
		if p.blocked != nil {
			return pairs, r, fmt.Errorf("start %d follows unreconciled evidence", s.ID)
		}
		if p.retry {
			p.epoch++
			p.retry = false
			for color, id := range p.colors {
				if id != 0 && !gameFault(j.attempts[id-1].result.Game.Ending) {
					p.colors[color] = 0
				}
			}
		}
		color := colorIndex(s.CandidateWhite)
		if p.epoch != s.Epoch || p.colors[color] != 0 ||
			p.colors == [2]int{} && s.CandidateWhite != j.manifest.Schedule[s.Pair-1].WhiteFirst {
			return pairs, r, fmt.Errorf("start %d duplicates or diverges from the pair schedule", s.ID)
		}
		if a.result == nil {
			r.CPU += s.CPUReserve
			r.Wall += s.WallReserve
			if a.reconciled {
				p.retry = true
			} else {
				p.blocked = fmt.Errorf("start %d has missing result evidence and remains charged", s.ID)
			}
			continue
		}
		r.CPU += a.result.CPU
		r.Wall += a.result.Wall
		g := a.result.Game
		switch {
		case validGameResult(g.Result):
			p.colors[color] = s.ID
		case g.Result == "*" && g.Ending == "interrupted":
			p.retry = true
		default:
			p.blocked = fmt.Errorf("start %d incomplete: %s", s.ID, g.Ending)
		}
	}
	var bins [5]int
	var times, responses []time.Duration
	for i := range pairs {
		p := &pairs[i]
		if p.retry {
			p.epoch++
			for color, id := range p.colors {
				if id != 0 && !gameFault(j.attempts[id-1].result.Game.Ending) {
					p.colors[color] = 0
				}
			}
		}
		if slices.Contains(p.colors[:], 0) {
			continue
		}
		r.Pairs = append(r.Pairs, completePair{i + 1, p.colors})
		points := 0
		for color, id := range p.colors {
			attempt := j.attempts[id-1].result
			g := attempt.Game
			times = append(times, attempt.Wall)
			for _, turn := range g.Turns {
				if turn.Side < 0 || turn.Side >= len(turn.Before) {
					return pairs, r, fmt.Errorf("invalid clock side in start %d", id)
				}
				margin := turn.Before[turn.Side] - turn.Elapsed
				if len(responses) == 0 || margin < r.Timing.MinMargin {
					r.Timing.MinMargin = margin
				}
				responses = append(responses, turn.Elapsed)
			}
			for _, process := range g.Processes {
				if process.Forced {
					r.Timing.ForcedExits++
				}
			}
			if g.RSS != nil {
				r.Timing.RSSSamples += g.RSS.Samples
				r.Timing.RSSPeakKiB = max(r.Timing.RSSPeakKiB, g.RSS.PeakKiB[0], g.RSS.PeakKiB[1])
				if g.RSS.Samples == 0 || g.RSS.Error != "" {
					r.Timing.RSSMissing++
				}
			} else if j.manifest.Profile.RSSMS > 0 {
				r.Timing.RSSMissing++
			}
			s := gameHalfPoints(g.Result, color == 1)
			points += s
			switch s {
			case 0:
				r.Losses++
			case 1:
				r.Draws++
			case 2:
				r.Wins++
			}
			if gameFault(g.Ending) {
				r.Faults++
			}
		}
		bins[points]++
	}
	r.Excluded = r.Starts - 2*len(r.Pairs)
	r.Stats = summarizePairs(bins)
	slices.Sort(times)
	slices.Sort(responses)
	r.Timing.GameMedian, r.Timing.GameP95, r.Timing.GameMax =
		durationQuantile(times, .5), durationQuantile(times, .95), durationQuantile(times, 1)
	r.Timing.MoveP95, r.Timing.MoveP99, r.Timing.MoveMax =
		durationQuantile(responses, .95), durationQuantile(responses, .99), durationQuantile(responses, 1)
	return pairs, r, nil
}

func (j *runJournal) play(ctx context.Context, pair scheduledPair, epoch int, white bool) error {
	started := time.Now()
	cpuStart, err := runnerCPU()
	if err != nil {
		return err
	}
	start := attemptStart{
		ID: len(j.attempts) + 1, Pair: pair.ID, Epoch: epoch, CandidateWhite: white,
		ManifestSHA: j.hash, Started: started.UTC(),
		WallReserve: j.manifest.Limits.Game + time.Second, CPUReserve: 3 * (j.manifest.Limits.Game + time.Second),
	}
	if err := writeRunJSON(j.path("start", start.ID), start); err != nil {
		return err
	}
	trace, err := os.OpenFile(j.tracePath(start.ID), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	traceWriter := json.NewEncoder(trace)
	paths := j.manifest.Executables
	actors := j.manifest.Actors
	if !white {
		paths[0], paths[1] = paths[1], paths[0]
		actors[0], actors[1] = actors[1], actors[0]
	}
	for i, executable := range paths {
		paths[i] = filepath.Join(j.dir, executable)
	}
	game := playIncrement(ctx, j.manifest.Limits.Game, paths, [2]map[string]string{actors[0].Options, actors[1].Options},
		pair.Opening, j.manifest.Profile, func(turn clockTurn) error { return traceWriter.Encode(turn) })
	err = trace.Sync()
	if closeErr := trace.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	traceSHA, err := digest(j.tracePath(start.ID))
	if err != nil {
		return err
	}
	cpuEnd, err := runnerCPU()
	if err != nil {
		return err
	}
	cpu := cpuEnd - cpuStart + game.Processes[0].CPU + game.Processes[1].CPU
	if game.RSS != nil {
		cpu += game.RSS.CPU
	}
	result := attemptResult{start, game, cpu, time.Since(started), traceSHA}
	if err := writeRunJSON(j.path("result", start.ID), result); err != nil {
		return err
	}
	j.attempts = append(j.attempts, attempt{start: start, result: &result})
	return nil
}

func (j *runJournal) run(ctx context.Context) error {
	for {
		pairs, report, err := j.progress()
		if err != nil {
			return err
		}
		j.report = report
		if err := writeRunJSON(filepath.Join(j.dir, "increment-summary.json"), report); err != nil {
			return err
		}
		for _, complete := range report.Pairs {
			path := j.path("pair", complete.Pair)
			var have completePair
			err := readRunJSON(path, &have)
			if errors.Is(err, os.ErrNotExist) {
				err = writeRunJSON(path, complete)
			} else if err == nil && have != complete {
				err = fmt.Errorf("pair checkpoint %d changed", complete.Pair)
			}
			if err != nil {
				return err
			}
		}
		if report.CPU > j.manifest.Limits.CPU || report.Wall > j.manifest.Limits.Wall {
			return fmt.Errorf("measured consumption exceeds run budget")
		}
		if len(report.Pairs) == report.Planned {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		p := pairs[len(report.Pairs)]
		pair := j.manifest.Schedule[len(report.Pairs)]
		if p.blocked != nil {
			return p.blocked
		}
		missing := 0
		for _, id := range p.colors {
			if id == 0 {
				missing++
			}
		}
		reserve := time.Duration(missing) * (j.manifest.Limits.Game + time.Second)
		if report.Starts+missing > j.manifest.Limits.Starts || report.Wall+reserve > j.manifest.Limits.Wall ||
			report.CPU+3*reserve > j.manifest.Limits.CPU {
			return fmt.Errorf("remaining budget does not cover both scheduled colors")
		}
		white := pair.WhiteFirst
		if p.colors[colorIndex(white)] != 0 {
			white = !white
		}
		if err := j.play(ctx, pair, p.epoch, white); err != nil {
			return err
		}
	}
}

func incrementCommand(args []string) error {
	fs := flag.NewFlagSet("increment", flag.ContinueOnError)
	dir := fs.String("dir", "", "New run directory, or exact existing directory with --resume")
	resume := fs.Bool("resume", false, "Continue this run from its frozen manifest")
	candidate := fs.String("candidate", "", "Candidate executable")
	reference := fs.String("reference", "", "Reference executable")
	candidateRevision := fs.String("candidate-revision", "", "Candidate source identity")
	referenceRevision := fs.String("reference-revision", "", "Reference source identity")
	openingFile := fs.String("openings", "", "One complete startpos UCI history per pair")
	seed := fs.Uint64("seed", 0, "Pair order and first color seed")
	base := fs.Int64("base-ms", 0, "Initial clock in milliseconds")
	increment := fs.Int64("inc-ms", 0, "Increment in milliseconds")
	plies := fs.Int("watchdog-plies", 600, "Stop incomplete at this number of plies")
	rss := fs.Int("rss-ms", 0, "Sample process RSS with ps every N milliseconds, or zero to disable")
	game := fs.Duration("game-wall", 0, "Absolute watchdog per game")
	wall := fs.Duration("wall", 0, "Total occupied wall budget for this run")
	cpu := fs.Duration("cpu", 0, "Total aggregate CPU budget for this run")
	starts := fs.Int("starts", 0, "Total budget for game starts")
	host := fs.String("host", "", "Host power/OS/slot profile")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dir == "" || fs.NArg() != 0 {
		return fmt.Errorf("specify a run directory")
	}
	var err error
	if *dir, err = filepath.Abs(*dir); err != nil {
		return err
	}
	if !*resume {
		if *candidate == "" || *reference == "" || *candidateRevision == "" || *referenceRevision == "" || *openingFile == "" {
			return fmt.Errorf("specify two executables, source revisions and an opening file")
		}
		if err = os.Mkdir(*dir, 0700); err != nil {
			return err
		}
	} else {
		fs.Visit(func(f *flag.Flag) {
			if f.Name != "resume" && f.Name != "dir" {
				err = fmt.Errorf("resume uses the frozen manifest without other options")
			}
		})
		if err != nil {
			return err
		}
	}
	lock, err := lockRun(filepath.Join(*dir, "run.lock"))
	if err != nil {
		return err
	}
	defer lock.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	hostName, err := os.Hostname()
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	runnerSHA, err := digest(exe)
	if err != nil {
		return err
	}
	if !*resume {
		openingData, err := os.ReadFile(*openingFile)
		if err != nil {
			return err
		}
		openings, err := parseOpeningLines(openingData)
		if err != nil {
			return err
		}
		openingSHA := fmt.Sprintf("%x", sha256.Sum256(openingData))
		m := incrementManifest{
			Schema: 1, Created: time.Now().UTC(), Machine: *host, Hostname: hostName,
			Platform: runtime.GOOS + "/" + runtime.GOARCH, GoVersion: runtime.Version(),
			RunnerSHA: runnerSHA, OpeningSHA: openingSHA, Seed: *seed,
			Profile: clockProfile{*base, *increment, *plies, *rss}, Limits: runLimits{*starts, *wall, *cpu, *game},
			Schedule: pairedSchedule(openings, *seed),
		}
		for i, path := range [2]string{*candidate, *reference} {
			role := [2]string{"candidate", "reference"}[i]
			executable, err := exec.LookPath(path)
			if err != nil {
				return err
			}
			snapshot, err := snapshotEngine(executable, *dir, role)
			if err != nil {
				return err
			}
			if err := syncRunDir(filepath.Dir(snapshot)); err != nil {
				return err
			}
			m.Executables[i], err = filepath.Rel(*dir, snapshot)
			if err != nil {
				return err
			}
			hash, err := digest(snapshot)
			if err != nil {
				return err
			}
			m.Actors[i] = identity{Label: role, SHA256: hash, Revision: [2]string{*candidateRevision, *referenceRevision}[i]}
		}
		if err = validateIncrementManifest(m); err != nil {
			return err
		}
		manifest := filepath.Join(*dir, "manifest.json")
		if err = writeRunJSON(manifest, m); err != nil {
			return err
		}
		sha, err := digest(manifest)
		if err != nil {
			return err
		}
		if err = writeRunJSON(filepath.Join(*dir, "manifest-sha256.json"), sha); err != nil {
			return err
		}
	}
	j, err := loadJournal(*dir)
	if err != nil {
		return err
	}
	if j.manifest.RunnerSHA != runnerSHA || j.manifest.Hostname != hostName {
		return fmt.Errorf("runner or host changed since manifest freeze")
	}
	for i, path := range j.manifest.Executables {
		sha, err := digest(filepath.Join(*dir, path))
		if err != nil || j.manifest.Actors[i].SHA256 != sha {
			return fmt.Errorf("engine snapshot changed: %s: %v", path, err)
		}
	}
	err = j.run(ctx)
	fmt.Printf("%d/%d complete pairs, %d starts, CPU %v, occupied wall %v\n",
		len(j.report.Pairs), j.report.Planned, j.report.Starts, j.report.CPU, j.report.Wall)
	return err
}

func incrementResolveCommand(args []string) error {
	flags := flag.NewFlagSet("increment-resolve", flag.ContinueOnError)
	dir := flags.String("dir", "", "Run directory")
	id := flags.Int("start", 0, "Unaccounted start to reconcile")
	reason := flags.String("reason", "", "Verified infrastructure cause")
	path := flags.String("evidence", "", "Independent evidence of the interruption")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *dir == "" || *id <= 0 || strings.TrimSpace(*reason) == "" || *path == "" || flags.NArg() != 0 {
		return fmt.Errorf("specify a run directory, missing start, verified cause and evidence file")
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
	if *id != len(j.attempts) || j.attempts[*id-1].result != nil || j.attempts[*id-1].reconciled {
		return fmt.Errorf("only the last start with unaccounted evidence can be reconciled")
	}
	file, err := os.Open(*path)
	if err != nil {
		return err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 1<<20+1))
	if err != nil {
		return err
	}
	if len(data) == 0 || len(data) > 1<<20 {
		return fmt.Errorf("evidence file must contain 1 byte to 1 MiB")
	}
	recovery := recoveredAttempt{j.attempts[*id-1].start, *reason, data, fmt.Sprintf("%x", sha256.Sum256(data))}
	return writeRunJSON(j.path("recovery", *id), recovery)
}
