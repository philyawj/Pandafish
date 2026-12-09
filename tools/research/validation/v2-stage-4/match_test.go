//go:build stage4match

package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Stage 2's dispatcher uses the same two-runner topology for the eight-pair
// calibration. This harness applies it to the larger, frozen Stage 4 lanes.
type stage4MatchPlan struct {
	Runner, Candidate, Revision, Reference, Parent string
	Openings, Directory                            string
	Offset, Pairs, BaseMS, IncrementMS             int
	Seed                                           uint64
	Wall, CPU, Game                                time.Duration
	Starts                                         int
}

func readStage4MatchPlan(t *testing.T) stage4MatchPlan {
	t.Helper()
	var plan stage4MatchPlan
	if err := readRunJSON(os.Getenv("STAGE4_MATCH_PLAN"), &plan); err != nil {
		t.Fatal(err)
	}
	if plan.Pairs != 32 && plan.Pairs != 128 || plan.Offset < 0 ||
		plan.Starts < plan.Pairs || plan.Starts%2 != 0 || plan.Wall <= 0 || plan.CPU <= 0 ||
		plan.Game <= 0 || !(plan.Pairs == 32 && plan.BaseMS == 5000 && plan.IncrementMS == 50 ||
		plan.Pairs == 128 && plan.BaseMS == 10000 && plan.IncrementMS == 100) {
		t.Fatal("invalid Stage 4 lane")
	}
	return plan
}

func TestStage4Dispatch(t *testing.T) {
	p := readStage4MatchPlan(t)
	data, err := os.ReadFile(p.Openings)
	if err != nil {
		t.Fatal(err)
	}
	families := strings.Split(strings.TrimSpace(string(data)), "\n")
	if p.Offset+p.Pairs > len(families) {
		t.Fatal("source allocation too small")
	}
	if err := os.Mkdir(p.Directory, 0750); err != nil {
		t.Fatal(err)
	}
	var plan [2][]string
	for i := range plan {
		var shard []string
		for j := range p.Pairs {
			if j/2%2 == i {
				shard = append(shard, families[p.Offset+j])
			}
		}
		slot := filepath.Join(p.Directory, fmt.Sprintf("slot-%d", i+1))
		if err := os.WriteFile(slot+".txt", []byte(strings.Join(shard, "\n")+"\n"), 0640); err != nil {
			t.Fatal(err)
		}
		plan[i] = []string{"increment", "-dir", slot,
			"-openings", slot + ".txt", "-seed", strconv.FormatUint(p.Seed+uint64(i), 10),
			"-candidate", p.Candidate, "-candidate-revision", p.Revision,
			"-reference", p.Reference, "-reference-revision", p.Parent,
			"-base-ms", strconv.Itoa(p.BaseMS), "-inc-ms", strconv.Itoa(p.IncrementMS),
			"-starts", strconv.Itoa(p.Starts / 2), "-rss-ms", "500",
			"-wall", p.Wall.String(), "-cpu", (p.CPU / 2).String(), "-game-wall", p.Game.String(),
			"-host", fmt.Sprintf("Apple M2 macOS 26.6.2 AC; qualified slot %d of 2", i+1)}
	}
	if err := writeRunJSON(filepath.Join(p.Directory, "dispatch.json"), plan); err != nil {
		t.Fatal(err)
	}
	var running []*exec.Cmd
	dispatchErr := error(nil)
	for _, args := range plan {
		log, err := os.OpenFile(args[2]+".log", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0640)
		if err != nil {
			dispatchErr = err
			break
		}
		defer log.Close()
		cmd := exec.Command(p.Runner, args...)
		cmd.Stdout, cmd.Stderr = log, log
		if err := cmd.Start(); err != nil {
			dispatchErr = err
			break
		}
		running = append(running, cmd)
	}
	for _, cmd := range running {
		dispatchErr = errors.Join(dispatchErr, cmd.Wait())
	}
	if dispatchErr != nil {
		t.Fatal(dispatchErr)
	}
}

func TestStage4MatchResult(t *testing.T) {
	p := readStage4MatchPlan(t)
	var aggregate struct {
		Starts, Wins, Draws, Losses, Faults, Excluded int
		Statistics                                    pairStatistics
		Slots                                         [2]incrementReport
		Reliable, Advance                             bool
	}
	aggregate.Reliable = true
	var bins [5]int
	families := make(map[string]bool, p.Pairs)
	for i := range aggregate.Slots {
		dir := filepath.Join(p.Directory, fmt.Sprintf("slot-%d", i+1))
		j, err := loadJournal(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, pair := range j.manifest.Schedule {
			family := strings.Join(pair.Opening, " ")
			if families[family] {
				t.Fatalf("opening repeated across slots: %s", family)
			}
			families[family] = true
		}
		files, err := filepath.Glob(filepath.Join(dir, "replay-*.json"))
		if err != nil || len(files) == 0 {
			t.Fatalf("missing replay evidence: %v", err)
		}
		var audit replayAudit
		if err := readRunJSON(files[len(files)-1], &audit); err != nil {
			t.Fatal(err)
		}
		_, r, err := j.progress()
		if err != nil {
			t.Fatal(err)
		}
		if !audit.Complete || audit.ManifestSHA != j.hash || len(r.Pairs) != p.Pairs/2 ||
			audit.Report.Starts != r.Starts || len(audit.Attempts) != p.Pairs {
			t.Fatal("independent replay does not cover the complete counted sample")
		}
		aggregate.Slots[i] = r
		aggregate.Reliable = aggregate.Reliable && r.Faults == 0 && r.Timing.ForcedExits == 0 &&
			r.Timing.RSSMissing == 0 && r.Timing.MinMargin > 0 && r.Timing.RSSPeakKiB <= 64*1024
		aggregate.Starts += r.Starts
		aggregate.Wins += r.Wins
		aggregate.Draws += r.Draws
		aggregate.Losses += r.Losses
		aggregate.Faults += r.Faults
		aggregate.Excluded += r.Excluded
		for j, n := range r.Stats.Bins {
			bins[j] += n
		}
	}
	aggregate.Statistics = summarizePairs(bins)
	aggregate.Advance = aggregate.Reliable && aggregate.Statistics.Pairs == p.Pairs &&
		(p.Pairs == 32 && aggregate.Statistics.Score >= .53 ||
			p.Pairs == 128 && aggregate.Statistics.Score >= .55 && aggregate.Statistics.Lower > .50)
	if err := writeRunJSON(filepath.Join(p.Directory, "stage4-result.json"), aggregate); err != nil {
		t.Fatal(err)
	}
}

func TestStage4Archive(t *testing.T) {
	p := readStage4MatchPlan(t)
	destination := os.Getenv("STAGE4_ARCHIVE")
	if destination == "" {
		t.Fatal("STAGE4_ARCHIVE is required")
	}
	if err := os.Mkdir(destination, 0750); err != nil {
		t.Fatal(err)
	}
	copyRecord := func(path, output string) {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(output, data, 0640); err != nil {
			t.Fatal(err)
		}
	}
	copyRecord(filepath.Join(p.Directory, "dispatch.json"), filepath.Join(destination, "dispatch.json"))
	if _, err := os.Stat(filepath.Join(p.Directory, "stage4-result.json")); err == nil {
		copyRecord(filepath.Join(p.Directory, "stage4-result.json"), filepath.Join(destination, "stage4-result.json"))
	}
	for i := 1; i <= 2; i++ {
		name := fmt.Sprintf("slot-%d", i)
		source, target := filepath.Join(p.Directory, name), filepath.Join(destination, name)
		if err := os.Mkdir(target, 0750); err != nil {
			t.Fatal(err)
		}
		copyRecord(source+".txt", target+".txt")
		copyRecord(source+".log", target+"-runner.txt")
		entries, err := os.ReadDir(source)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			file := entry.Name()
			if entry.IsDir() || filepath.Ext(file) != ".json" {
				continue
			}
			path := filepath.Join(source, file)
			if file != "manifest.json" {
				copyRecord(path, filepath.Join(target, file))
				continue
			}
			var manifest incrementManifest
			if err := readRunJSON(path, &manifest); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			manifest.Hostname = ""
			if err := writeRunJSON(filepath.Join(target, "manifest-public.json"), manifest); err != nil {
				t.Fatal(err)
			}
			digest := map[string]string{"sha256": fmt.Sprintf("%x", sha256.Sum256(raw))}
			if err := writeRunJSON(filepath.Join(target, "manifest-sha256.json"), digest); err != nil {
				t.Fatal(err)
			}
		}
	}
}
