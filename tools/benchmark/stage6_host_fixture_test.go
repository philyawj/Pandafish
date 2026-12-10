//go:build stage6qualification

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStage6HostIdentityFixtures(t *testing.T) {
	root := stage6Root(t)
	base := filepath.Join(root, "host-validation")
	if err := os.Mkdir(base, 0700); err != nil {
		t.Fatal(err)
	}
	runner := filepath.Join(root, "bin", "qualified-runner")
	enginePath := filepath.Join(root, "bin", "rc-darwin-arm64")
	stage6RequireDigest(t, runner, stage6RunnerSHA)
	stage6RequireDigest(t, enginePath, stage6RCSHA)
	stage6RequireDigest(t, "/opt/homebrew/bin/stockfish", stage6OracleSHA)
	openings := filepath.Join(root, "..", "..", "tools/research/validation/v2-stage-2/openings/calibration-confirm.txt")
	lines := strings.Split(strings.TrimSpace(string(stage6Read(t, openings))), "\n")
	if len(lines) != 8 {
		t.Fatal("expected eight original calibration families")
	}
	for i := range 2 {
		name := filepath.Join(base, fmt.Sprintf("openings-%d.txt", i+1))
		if err := os.WriteFile(name, []byte(strings.Join(lines[2*i:2*i+2], "\n")+"\n"), 0400); err != nil {
			t.Fatal(err)
		}
	}
	var reports [2][2]incrementReport
	for lane, name := range []string{"ordinary", "defined-load"} {
		dir := filepath.Join(base, name)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		var jobs [2][]string
		for i := range jobs {
			jobs[i] = []string{"increment", "-dir", filepath.Join(dir, fmt.Sprintf("slot-%d", i+1)),
				"-openings", filepath.Join(base, fmt.Sprintf("openings-%d.txt", i+1)), "-seed", fmt.Sprint(2606 + i),
				"-candidate", enginePath, "-candidate-revision", stage6RC,
				"-reference", enginePath, "-reference-revision", stage6RC,
				"-base-ms", "10000", "-inc-ms", "100", "-rss-ms", "500", "-starts", "4",
				"-game-wall", "110s", "-wall", "8m", "-cpu", "20m", "-host", "Stage 6 development-only M2 identity " + name}
		}
		if err := writeRunJSON(filepath.Join(dir, "dispatch.json"), jobs); err != nil {
			t.Fatal(err)
		}
		if lane == 0 {
			stage6RunLanes(t, dir, "play", runner, jobs, 8*time.Minute)
		} else {
			stage6FixtureContended(t, dir, runner, enginePath, jobs)
		}
		for i := range jobs {
			jobs[i] = []string{"increment-audit", "-dir", filepath.Join(dir, fmt.Sprintf("slot-%d", i+1)),
				"-stockfish", "/opt/homebrew/bin/stockfish", "-stockfish-sha256", stage6OracleSHA, "-wall", "2m"}
		}
		stage6RunLanes(t, dir, "replay", runner, jobs, 3*time.Minute)
		for slot := range jobs {
			s := filepath.Join(dir, fmt.Sprintf("slot-%d", slot+1))
			files, err := filepath.Glob(filepath.Join(s, "replay-*.json"))
			if err != nil || len(files) != 1 {
				t.Fatalf("unexpected replay receipt count: %v", err)
			}
			var audit replayAudit
			if err := readRunJSON(files[0], &audit); err != nil {
				t.Fatal(err)
			}
			r := audit.Report
			reports[lane][slot] = r
			if !audit.Complete || len(audit.Attempts) != 4 || len(r.Pairs) != 2 || r.Starts != 4 || r.Faults != 0 ||
				r.Timing.ForcedExits != 0 || r.Timing.MinMargin <= 250*time.Millisecond || r.Timing.RSSMissing != 0 || r.Timing.RSSPeakKiB > 64*1024 {
				t.Errorf("fixture %s slot %d did not meet the complete reliability gate", name, slot+1)
			}
		}
	}
	ordinary, loaded := reports[0], reports[1]
	ordinaryP99 := max(ordinary[0].Timing.MoveP99, ordinary[1].Timing.MoveP99)
	loadedP99 := max(loaded[0].Timing.MoveP99, loaded[1].Timing.MoveP99)
	if float64(loadedP99) > 1.25*float64(ordinaryP99) {
		t.Errorf("worst slot p99 %v exceeded 1.25 times ordinary %v", loadedP99, ordinaryP99)
	}
	for i, r := range loaded {
		quietShare := float64(ordinary[i].CPU) / float64(ordinary[i].Wall)
		loadedShare := float64(r.CPU) / float64(r.Wall)
		if loadedShare < .70 || loadedShare < .80*quietShare {
			t.Errorf("slot %d loaded CPU share %.3f below the gate (ordinary %.3f)", i+1, loadedShare, quietShare)
		}
	}
	if err := writeRunJSON(filepath.Join(base, "identity-decision.json"), struct {
		Reports [2][2]incrementReport
		Passed  bool
	}{reports, !t.Failed()}); err != nil {
		t.Fatal(err)
	}
}

func stage6FixtureContended(t *testing.T, dir, runner, enginePath string, jobs [2][]string) {
	t.Helper()
	var contenders []*engine
	start := time.Now()
	for range 2 {
		e, err := startEngine(enginePath, nil)
		if err != nil {
			t.Fatal(err)
		}
		contenders = append(contenders, e)
		defer e.close()
		sendPonderFixture(t, e, "go infinite")
	}
	stage6RunLanes(t, dir, "play", runner, jobs, 8*time.Minute)
	wall := time.Since(start)
	var cpu time.Duration
	for _, e := range contenders {
		out := e.close()
		cpu += out.CPU
		if out.Forced || out.Exit != "exit status 0" {
			t.Errorf("defined contention process exit: %+v", out)
		}
	}
	if cpu < wall {
		t.Errorf("defined workload used only %v CPU in %v wall", cpu, wall)
	}
	if err := writeRunJSON(filepath.Join(dir, "contender-usage.json"), struct{ Wall, CPU time.Duration }{wall, cpu}); err != nil {
		t.Fatal(err)
	}
}
