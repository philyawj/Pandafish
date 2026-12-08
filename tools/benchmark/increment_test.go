package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/philyawj/Pandafish/internal/rulesoracle"
)

func TestClockPrecision(t *testing.T) {
	for _, tc := range []struct {
		name, fault    string
		elapsed, after time.Duration
	}{
		{"just before deadline", "", time.Second - 1, 50*time.Millisecond + 1},
		{"on deadline", "flag", time.Second, 0},
		{"after deadline", "flag", time.Second + 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			turn := clockTurn{Side: 0, Before: [2]time.Duration{time.Second, time.Second - 1}, Elapsed: tc.elapsed}
			if cmd := clockCommand(turn.Before, 50); cmd != "go wtime 1000 btime 999 winc 50 binc 50" {
				t.Fatal(cmd)
			}
			applyClockTurn(&turn, 50*time.Millisecond)
			if turn.Fault != tc.fault || turn.After != [2]time.Duration{tc.after, time.Second - 1} {
				t.Fatal(turn)
			}
		})
	}
}

func TestIncrementPeerFaults(t *testing.T) {
	for _, tc := range []struct{ mode, fault string }{
		{"hang", "flag"}, {"crash", "crash"}, {"missing", "protocol"}, {"illegal", "illegal move"},
		{"truncated", "protocol"}, {"trailing", "protocol"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			path := helperPath(t, tc.mode)
			base := int64(500)
			if tc.mode == "hang" {
				base = 50
			}
			record := playIncrement(context.Background(), 2*time.Second, [2]string{path, path},
				[2]map[string]string{}, nil, clockProfile{base, 500, 20, 0}, func(clockTurn) error { return nil })
			if record.Ending != tc.fault || record.Result != "0-1" || len(record.Turns) != 1 {
				t.Fatalf("got %+v", record)
			}
			if record.Turns[0].After[0] >= time.Duration(base)*time.Millisecond {
				t.Fatalf("failed turn earned increment: %+v", record.Turns[0])
			}
		})
	}
}

func TestIncrementQueuedReplyDeadline(t *testing.T) {
	now := time.Now()
	e := engine{lines: make(chan uciLine, 1)}
	e.lines <- uciLine{"bestmove e2e4", now.Add(-time.Nanosecond)}
	if line, err := e.nextLine(now); err != nil || line.text != "bestmove e2e4" {
		t.Fatalf("previously received on-time line rejected: %+v %v", line, err)
	}
	e.lines <- uciLine{"bestmove e2e4", now}
	if _, err := e.nextLine(now); !errors.Is(err, errUCIDeadline) {
		t.Fatalf("line arriving at deadline accepted: %v", err)
	}
}

func testManifest(t *testing.T, dir, path string) incrementManifest {
	t.Helper()
	sha, err := digest(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"candidate", "reference"} {
		if _, err := snapshotEngine(path, dir, role); err != nil {
			t.Fatal(err)
		}
	}
	m := incrementManifest{
		Schema: 1, Machine: "functional fixture", Hostname: "fixture", Created: time.Now(),
		Profile: clockProfile{500, 10, 32, 0}, Limits: runLimits{8, time.Minute, 3 * time.Minute, 2 * time.Second},
		Actors:      [2]identity{{SHA256: sha}, {SHA256: sha}},
		Executables: [2]string{filepath.Join("candidate", filepath.Base(path)), filepath.Join("reference", filepath.Base(path))},
		Schedule:    pairedSchedule([][]string{{"f2f3", "e7e5"}}, 0),
	}
	file := filepath.Join(dir, "manifest.json")
	if err := writeRunJSON(file, m); err != nil {
		t.Fatal(err)
	}
	hash, err := digest(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeRunJSON(filepath.Join(dir, "manifest-sha256.json"), hash); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestIncrementRecoveryAndIndependentAudit(t *testing.T) {
	path := helperPath(t, "mate")
	dir := t.TempDir()
	m := testManifest(t, dir, path)
	open := func() *runJournal {
		t.Helper()
		j, err := loadJournal(dir)
		if err != nil {
			t.Fatal(err)
		}
		return j
	}
	j := open()
	// Finish one color, then start the second with a cancelled host context.
	if err := j.play(context.Background(), m.Schedule[0], 1, true); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := j.play(ctx, m.Schedule[0], 1, false); err != nil {
		t.Fatal(err)
	}
	j = open()
	if err := j.run(context.Background()); err != nil {
		t.Fatal(err)
	}
	stats := j.report
	if stats.Starts != 4 || stats.Excluded != 2 || stats.Stats.Bins != [5]int{0, 0, 1} ||
		stats.Pairs[0].AttemptID != [2]int{4, 3} || stats.CPU <= 0 || stats.Wall <= 0 {
		t.Fatalf("recovery %+v", stats)
	}
	j = open()
	if err := j.run(context.Background()); err != nil || !reflect.DeepEqual(stats, j.report) {
		t.Fatalf("complete evidence changed: %+v %v", j.report, err)
	}
	if oracle := os.Getenv("PANDAFISH_STOCKFISH"); oracle != "" {
		err := incrementAuditCommand([]string{"--dir", dir, "--stockfish", oracle,
			"--stockfish-sha256", os.Getenv("PANDAFISH_STOCKFISH_SHA256"), "--wall", "8s"})
		if err != nil {
			if records, _ := filepath.Glob(filepath.Join(dir, "replay-*.json")); len(records) != 0 {
				raw, _ := os.ReadFile(records[len(records)-1])
				t.Log(string(raw))
			}
			t.Fatal(err)
		}
	}
}

func TestIncrementGenuineFaultSurvivesRecovery(t *testing.T) {
	path := helperPath(t, "illegal")
	dir := t.TempDir()
	m := testManifest(t, dir, path)
	j, err := loadJournal(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = j.play(context.Background(), m.Schedule[0], 1, true); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err = j.play(ctx, m.Schedule[0], 1, false); err != nil {
		t.Fatal(err)
	}
	j, err = loadJournal(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = j.run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if r := j.report; r.Starts != 3 || r.Faults != 2 || r.Pairs[0].AttemptID != [2]int{3, 1} {
		t.Fatalf("original forfeit was replaced: %+v", r)
	}
}

func TestIncrementMissingResultCannotResetBudget(t *testing.T) {
	dir := t.TempDir()
	testManifest(t, dir, helperPath(t, "mate"))
	j, err := loadJournal(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = writeRunJSON(j.path("start", 1), attemptStart{1, 1, 1, true, j.hash, time.Now(), 9 * time.Second, 3 * time.Second}); err != nil {
		t.Fatal(err)
	}
	j, err = loadJournal(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := j.run(context.Background()); err == nil || !strings.Contains(err.Error(), "missing result evidence") {
		t.Fatalf("unexplained failure permitted to restart: %v", err)
	}
	if j.report.Starts != 1 || j.report.CPU != 9*time.Second || j.report.Wall != 3*time.Second {
		t.Fatalf("aborted start not charged: %+v", j.report)
	}
	evidence := filepath.Join(dir, "interruption.txt")
	if err := os.WriteFile(evidence, []byte("simulated supervisor loss before engine launch"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := incrementResolveCommand([]string{"-dir", dir, "-start", "1", "-reason", "supervisor interrupted before launch", "-evidence", evidence}); err != nil {
		t.Fatal(err)
	}
	j, err = loadJournal(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := j.run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if j.report.Starts != 3 || j.report.CPU < 9*time.Second || j.report.Wall < 3*time.Second ||
		j.report.Pairs[0].AttemptID != [2]int{3, 2} {
		t.Fatalf("recovery dropped a charge or color: %+v", j.report)
	}
}

func TestIndependentRuleEndings(t *testing.T) {
	for _, tc := range []struct {
		fen            string
		moves          bool
		check          bool
		repetitions    int
		result, reason string
	}{
		{"7k/6Q1/6K1/8/8/8/8/8 b - - 150 75", false, true, 1, "1-0", "Checkmate"},
		{"7k/5Q2/6K1/8/8/8/8/8 b - - 150 75", false, false, 1, "1/2-1/2", "Stalemate"},
		{"7k/8/6K1/8/8/8/8/R7 w - - 99 50", true, false, 2, "*", ""},
		{"7k/8/6K1/8/8/8/8/R7 w - - 100 50", true, false, 2, "1/2-1/2", "FiftyMoveRule"},
		{"7k/8/6K1/8/8/8/8/R7 w - - 150 75", true, false, 2, "1/2-1/2", "SeventyFiveMoveRule"},
		{"7k/8/6K1/8/8/8/8/R7 w - - 16 9", true, false, 3, "1/2-1/2", "ThreefoldRepetition"},
		{"7k/8/6K1/8/8/8/8/R7 w - - 16 9", true, false, 5, "1/2-1/2", "FivefoldRepetition"},
		{"7k/8/6K1/8/8/8/8/N7 w - - 16 9", true, false, 1, "1/2-1/2", "InsufficientMaterial"},
	} {
		p := rulesoracle.Position{FEN: tc.fen, Checked: tc.check}
		if tc.moves {
			p.Moves = map[string]uint64{"g6f6": 1}
		}
		if result, reason := replayEnding(p, tc.repetitions); result != tc.result || reason != tc.reason {
			t.Errorf("%s: got %s %s want %s %s", tc.fen, result, reason, tc.result, tc.reason)
		}
	}
}
