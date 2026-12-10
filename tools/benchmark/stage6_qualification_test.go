//go:build stage6qualification

package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	stage6CipherSHA = "586da557c45c548d95638102dc5519efbe8f1a63625199872bcf2f8c2eb6c9f1"
	stage6PlainSHA  = "4cf0e7bf668be4d7be3d2c922591744d383a51cc5caea2a04eefd9b05e81c697"
	stage6RunnerSHA = "4b873764d1536963031fc17094fb2afd57c044aacf455d1f1a56e8e1556b4853"
	stage6OracleSHA = "dc2f18c34ae962dff591b66147d220ec06e61d756b93d8a4f5e04fd8e55c251f"
	stage6RC        = "f316477032f50615a445d3f40203fe8b895ebc07"
	stage6RCSHA     = "20b950cb52a12376799162af1b05242a597d47c69f2cd91304166fa1a068932b"
	stage6V1        = "27a34937c2aaee23d6e22bf60cee9b0075c16ad6"
	stage6V1SHA     = "085346c77e8d4e0040a9002e4182714a9ff3cab950b6ed4e88b654ffa01624e3"
	stage6Families  = 192
)

func stage6RequireDigest(t *testing.T, path, want string) {
	t.Helper()
	got, err := digest(path)
	if err != nil || got != want {
		t.Fatalf("%s: SHA-256 %s, want %s: %v", filepath.Base(path), got, want, err)
	}
}

func stage6Read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func stage6Root(t *testing.T) string {
	t.Helper()
	root := os.Getenv("PANDAFISH_STAGE6_DIR")
	if !filepath.IsAbs(root) {
		t.Fatal("PANDAFISH_STAGE6_DIR must be absolute")
	}
	return root
}

func TestStage6FreezeHoldout(t *testing.T) {
	root := stage6Root(t)
	frozen := filepath.Join(root, "private", "frozen")
	if _, err := os.Lstat(frozen); !os.IsNotExist(err) {
		t.Fatalf("freeze directory must be absent before opening the holdout: %v", err)
	}
	for _, artifact := range []struct{ name, sha string }{
		{"qualified-runner", stage6RunnerSHA}, {"rc-darwin-arm64", stage6RCSHA}, {"v1", stage6V1SHA},
	} {
		stage6RequireDigest(t, filepath.Join(root, "bin", artifact.name), artifact.sha)
	}
	stage6RequireDigest(t, "/opt/homebrew/bin/stockfish", stage6OracleSHA)
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" || runtime.Version() != "go1.25.0" {
		t.Fatal("unexpected freeze platform or toolchain")
	}
	repo := filepath.Join(root, "..", "..")
	sealed := stage6Read(t, filepath.Join(repo, "tools/research/validation/v2-stage-2/openings/final-schedule.sealed"))
	if fmt.Sprintf("%x", sha256.Sum256(sealed)) != stage6CipherSHA {
		t.Fatal("ciphertext commitment mismatch")
	}
	keyPath := filepath.Join(repo, "tmp/v2-stage-2/final-opening-key")
	info, err := os.Lstat(keyPath)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || info.Size() != 32 {
		t.Fatalf("missing or invalid owner-local key metadata: %v", err)
	}
	key := stage6Read(t, keyPath)
	block, err := aes.NewCipher(key)
	clear(key)
	if err != nil {
		t.Fatal(err)
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := aead.Open(nil, nil, sealed, []byte("Pandafish v2 Stage 6 opening schedule"))
	if err != nil {
		t.Fatal("Stage 6 schedule authentication failed")
	}
	if fmt.Sprintf("%x", sha256.Sum256(plain)) != stage6PlainSHA {
		t.Fatal("plaintext commitment mismatch")
	}
	var holdout struct {
		Seed     uint64   `json:"pair_seed"`
		Openings []string `json:"openings"`
	}
	if err := json.Unmarshal(plain, &holdout); err != nil || len(holdout.Openings) != stage6Families {
		t.Fatal("committed schedule does not contain 192 opening families")
	}
	clear(plain)
	seen := make(map[string]bool, stage6Families)
	for _, opening := range holdout.Openings {
		if len(strings.Fields(opening)) != 4 || seen[opening] {
			t.Fatal("wrong history length or duplicate in committed schedule")
		}
		seen[opening] = true
	}
	hostname, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(frozen, 0700); err != nil {
		t.Fatal(err)
	}
	for slot := range 2 {
		var lines []string
		for i, opening := range holdout.Openings {
			if i/2%2 == slot {
				lines = append(lines, opening)
			}
		}
		data := []byte(strings.Join(lines, "\n") + "\n")
		openings, err := parseOpeningLines(data)
		if err != nil || len(openings) != stage6Families/2 {
			t.Fatal("invalid balanced shard")
		}
		seed := holdout.Seed + uint64(slot)
		m := incrementManifest{
			Schema: 1, Machine: fmt.Sprintf("Apple M2 macOS 26.6.2 AC; qualified slot %d of 2", slot+1),
			Hostname: hostname, Platform: "darwin/arm64", GoVersion: runtime.Version(), RunnerSHA: stage6RunnerSHA,
			OpeningSHA: fmt.Sprintf("%x", sha256.Sum256(data)), Seed: seed,
			Profile: clockProfile{10000, 100, 600, 500}, Limits: runLimits{240, 3*time.Hour + 50*time.Minute, 4 * time.Hour, 110 * time.Second},
			Actors:      [2]identity{{Label: "candidate", SHA256: stage6RCSHA, Revision: stage6RC}, {Label: "reference", SHA256: stage6V1SHA, Revision: stage6V1}},
			Executables: [2]string{"candidate/rc-darwin-arm64", "reference/v1"}, Schedule: pairedSchedule(openings, seed),
		}
		if err := validateIncrementManifest(m); err != nil {
			t.Fatalf("slot %d manifest fails runner validation", slot+1)
		}
		prefix := filepath.Join(frozen, fmt.Sprintf("slot-%d", slot+1))
		if err := os.WriteFile(prefix+".txt", data, 0400); err != nil {
			t.Fatal(err)
		}
		if err := writeRunJSON(prefix+".json", m); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(prefix+".json", 0400); err != nil {
			t.Fatal(err)
		}
		sha, err := digest(prefix + ".json")
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("slot %d frozen: 96 families, 48 candidate-White first, 48 candidate-Black first; openings SHA-256 %s, manifest SHA-256 %s", slot+1, m.OpeningSHA, sha)
	}
}

func TestStage6PrimaryDecision(t *testing.T) {
	root := stage6Root(t)
	var activation time.Time
	if err := readRunJSON(filepath.Join(root, "receipts", "host-policy-activation.json"), &activation); err != nil || activation.IsZero() {
		t.Fatalf("host amendment activation receipt required: %v", err)
	}
	var epochs [2]stage6EpochTiming
	result := struct {
		ScheduledPairs, CompletedPairs, CountedGames, ReplayPasses int
		Wins, Draws, Losses, Faults, Starts, Excluded              int
		UnfinishedAttempts, SupersededFinished, ReplacementStarts  int
		Statistics                                                 pairStatistics
		RelativeElo                                                [3]*float64
		HostEpochs                                                 [2]stage6EpochTiming
		HostComparable                                             bool
		Reliable, Passed                                           bool
		Slots                                                      [2]incrementReport
	}{ScheduledPairs: stage6Families, Reliable: true}
	var bins [5]int
	for slot := range result.Slots {
		name := fmt.Sprintf("slot-%d", slot+1)
		dir := filepath.Join(root, "private", "campaign", name)
		j, err := loadJournal(dir)
		if err != nil {
			t.Fatal(err)
		}
		stage6VerifyFrozen(t, root, name, j)
		_, report, err := j.progress()
		if err != nil {
			t.Fatal(err)
		}
		files, err := filepath.Glob(filepath.Join(dir, "replay-*.json"))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s independent replay missing: %v", name, err)
		}
		var audit replayAudit
		if err := readRunJSON(files[len(files)-1], &audit); err != nil {
			t.Fatal(err)
		}
		if audit.ManifestSHA != j.hash || audit.OracleSHA != stage6OracleSHA || !reflect.DeepEqual(audit.Report, report) {
			t.Fatalf("%s replay identity or game report differs", name)
		}
		counted := make(map[int]bool, 2*len(report.Pairs))
		for _, pair := range report.Pairs {
			for _, id := range pair.AttemptID {
				counted[id] = true
				a := j.attempts[id-1]
				epoch := 0
				if !a.start.Started.Before(activation) {
					epoch = 1
				}
				epochs[epoch].add(a.result)
				if audit.Attempts[id] == "pass" {
					result.ReplayPasses++
				}
			}
		}
		for _, attempt := range j.attempts {
			if attempt.start.Epoch > 1 {
				result.ReplacementStarts++
			}
			if attempt.result == nil || !validGameResult(attempt.result.Game.Result) {
				result.UnfinishedAttempts++
			} else if !counted[attempt.start.ID] {
				result.SupersededFinished++
			}
		}
		result.Slots[slot] = report
		result.CompletedPairs += len(report.Pairs)
		result.CountedGames += report.Wins + report.Draws + report.Losses
		result.Wins += report.Wins
		result.Draws += report.Draws
		result.Losses += report.Losses
		result.Faults += report.Faults
		result.Starts += report.Starts
		result.Excluded += report.Excluded
		result.Reliable = result.Reliable && audit.Complete && report.Planned == stage6Families/2 &&
			len(report.Pairs) == report.Planned && len(audit.Attempts) == 2*report.Planned &&
			report.Faults == 0 && report.Timing.ForcedExits == 0 && report.Timing.RSSMissing == 0 &&
			report.Timing.MinMargin > 0 && report.Timing.RSSPeakKiB <= 64*1024
		for i, count := range report.Stats.Bins {
			bins[i] += count
		}
	}
	result.Statistics = summarizePairs(bins)
	for i := range epochs {
		epochs[i].finish()
	}
	result.HostEpochs = epochs
	before, after := epochs[0], epochs[1]
	result.HostComparable = before.Games == 30 && after.Games == 354 &&
		float64(after.MoveP99) <= 1.25*float64(before.MoveP99) && after.MarginP01 > 250*time.Millisecond &&
		after.CPUShare >= .70 && after.CPUShare >= .80*before.CPUShare
	stat := result.Statistics
	for i, score := range [...]float64{stat.Score, stat.Lower, stat.Upper} {
		if score > 0 && score < 1 {
			elo := 400 * math.Log10(score/(1-score))
			result.RelativeElo[i] = &elo
		}
	}
	result.Passed = result.Reliable && result.HostComparable && result.CompletedPairs == stage6Families && stat.Pairs == stage6Families &&
		result.CountedGames == 2*stage6Families && result.ReplayPasses == result.CountedGames && stat.Score >= .55 && stat.Lower > .50
	if err := writeRunJSON(filepath.Join(root, "receipts", "primary-decision.json"), result); err != nil {
		t.Fatal(err)
	}
}

type stage6EpochTiming struct {
	Games, Moves       int
	CPU, Wall          time.Duration
	MoveP99, MarginP01 time.Duration
	MinimumMargin      time.Duration
	CPUShare           float64
	responses, margins []time.Duration
}

func (s *stage6EpochTiming) add(r *attemptResult) {
	s.Games++
	s.CPU += r.CPU
	s.Wall += r.Wall
	for _, clock := range r.Game.Turns {
		s.responses = append(s.responses, clock.Elapsed)
		s.margins = append(s.margins, clock.Before[clock.Side]-clock.Elapsed)
	}
}

func (s *stage6EpochTiming) finish() {
	s.Moves = len(s.responses)
	if s.Wall > 0 && s.Moves > 0 {
		slices.Sort(s.responses)
		slices.Sort(s.margins)
		s.MoveP99 = durationQuantile(s.responses, .99)
		s.MarginP01 = durationQuantile(s.margins, .01)
		s.MinimumMargin = s.margins[0]
		s.CPUShare = float64(s.CPU) / float64(s.Wall)
	}
	s.responses, s.margins = nil, nil
}

func stage6VerifyFrozen(t *testing.T, root, name string, j *runJournal) {
	t.Helper()
	var frozen incrementManifest
	if err := readRunJSON(filepath.Join(root, "private", "frozen", name+".json"), &frozen); err != nil {
		t.Fatal(err)
	}
	actual := j.manifest
	actual.Created = time.Time{}
	if !reflect.DeepEqual(frozen, actual) {
		t.Fatalf("%s runner manifest differs from prelaunch freeze", name)
	}
}

func TestStage6PrimaryPlay(t *testing.T) {
	root := stage6Root(t)
	private := filepath.Join(root, "private")
	base := filepath.Join(private, "campaign")
	if err := os.Mkdir(base, 0700); err != nil {
		t.Fatal(err)
	}
	runner := filepath.Join(root, "bin", "qualified-runner")
	stage6RequireDigest(t, runner, stage6RunnerSHA)
	var jobs [2][]string
	for slot := range jobs {
		name := fmt.Sprintf("slot-%d", slot+1)
		input := filepath.Join(private, "frozen", name)
		var manifest incrementManifest
		if err := readRunJSON(input+".json", &manifest); err != nil {
			t.Fatal(err)
		}
		stage6RequireDigest(t, input+".txt", manifest.OpeningSHA)
		jobs[slot] = []string{"increment", "-dir", filepath.Join(base, name),
			"-openings", input + ".txt", "-seed", strconv.FormatUint(manifest.Seed, 10),
			"-candidate", filepath.Join(root, "bin", "rc-darwin-arm64"), "-candidate-revision", stage6RC,
			"-reference", filepath.Join(root, "bin", "v1"), "-reference-revision", stage6V1,
			"-base-ms", "10000", "-inc-ms", "100", "-rss-ms", "500", "-starts", "240",
			"-game-wall", "110s", "-wall", "3h50m", "-cpu", "4h", "-host", manifest.Machine}
	}
	if err := writeRunJSON(filepath.Join(base, "dispatch.json"), jobs); err != nil {
		t.Fatal(err)
	}
	stage6RunLanes(t, base, "play", runner, jobs, 3*time.Hour+50*time.Minute)
}

type stage6Usage struct {
	Start, End time.Time
	Wall, CPU  time.Duration
	Failures   []string
}

func TestStage6PrimaryResume(t *testing.T) {
	root := stage6Root(t)
	var qualification struct {
		Reports [2][2]incrementReport
		Passed  bool
	}
	if err := readRunJSON(filepath.Join(root, "host-validation", "identity-decision.json"), &qualification); err != nil || !qualification.Passed {
		t.Fatalf("passed development identity validation required: %v", err)
	}
	var activation time.Time
	if err := readRunJSON(filepath.Join(root, "receipts", "host-policy-activation.json"), &activation); err != nil || activation.IsZero() || activation.After(time.Now()) {
		t.Fatalf("host amendment activation receipt required: %v", err)
	}
	base := filepath.Join(root, "private", "campaign")
	runner := filepath.Join(root, "bin", "qualified-runner")
	stage6RequireDigest(t, runner, stage6RunnerSHA)
	receipts, err := filepath.Glob(filepath.Join(base, "play*-usage.json"))
	if err != nil || len(receipts) == 0 {
		t.Fatal("original play usage receipt required for resume")
	}
	wall := 3*time.Hour + 50*time.Minute
	for _, receipt := range receipts {
		var usage stage6Usage
		if err := readRunJSON(receipt, &usage); err != nil || usage.Wall <= 0 {
			t.Fatalf("invalid play usage receipt: %v", err)
		}
		wall -= usage.Wall
	}
	if wall <= 2*111*time.Second {
		t.Fatal("remaining shared occupied time cannot cover a pair")
	}
	var jobs [2][]string
	for slot := range jobs {
		name := fmt.Sprintf("slot-%d", slot+1)
		dir := filepath.Join(base, name)
		j, err := loadJournal(dir)
		if err != nil {
			t.Fatal(err)
		}
		stage6VerifyFrozen(t, root, name, j)
		if _, err := os.Stat(filepath.Join(dir, fmt.Sprintf("pair-%06d.json", len(j.manifest.Schedule)))); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		jobs[slot] = []string{"increment", "-resume", "-dir", dir}
	}
	previous, err := filepath.Glob(filepath.Join(base, "play-resume-*-dispatch.json"))
	if err != nil {
		t.Fatal(err)
	}
	phase := fmt.Sprintf("play-resume-%02d", len(previous)+1)
	if err := writeRunJSON(filepath.Join(base, phase+"-dispatch.json"), jobs); err != nil {
		t.Fatal(err)
	}
	stage6RunLanes(t, base, phase, runner, jobs, wall)
}

func TestStage6PrimaryReplay(t *testing.T) {
	root := stage6Root(t)
	base := filepath.Join(root, "private", "campaign")
	runner := filepath.Join(root, "bin", "qualified-runner")
	stage6RequireDigest(t, runner, stage6RunnerSHA)
	stage6RequireDigest(t, "/opt/homebrew/bin/stockfish", stage6OracleSHA)
	var jobs [2][]string
	for slot := range jobs {
		name := fmt.Sprintf("slot-%d", slot+1)
		jobs[slot] = []string{"increment-audit", "-dir", filepath.Join(base, name),
			"-stockfish", "/opt/homebrew/bin/stockfish", "-stockfish-sha256", stage6OracleSHA, "-wall", "25m"}
	}
	if err := writeRunJSON(filepath.Join(base, "replay-dispatch.json"), jobs); err != nil {
		t.Fatal(err)
	}
	stage6RunLanes(t, base, "replay", runner, jobs, 26*time.Minute)
}

func stage6RunLanes(t *testing.T, base, phase, executable string, jobs [2][]string, wall time.Duration) {
	t.Helper()
	play := strings.HasPrefix(phase, "play")
	hostLog, err := os.OpenFile(filepath.Join(base, phase+"-host.txt"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer hostLog.Close()
	start := time.Now()
	if err := stage6Preflight(hostLog, play); err != nil {
		t.Fatal(err)
	}
	var running [2]*exec.Cmd
	defer func() {
		for _, cmd := range running {
			if cmd != nil {
				cmd.Process.Signal(os.Interrupt)
			}
		}
	}()
	type laneExit struct {
		slot int
		err  error
	}
	exits := make(chan laneExit, 2)
	remaining := 0
	for slot, args := range jobs {
		if len(args) == 0 {
			continue
		}
		log, err := os.OpenFile(filepath.Join(base, fmt.Sprintf("%s-slot-%d.txt", phase, slot+1)), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		defer log.Close()
		cmd := exec.Command(executable, args...)
		cmd.Env = append(os.Environ(), "GOMAXPROCS=1", "PANDAFISH_TRACE_DIR=")
		cmd.Stdout, cmd.Stderr = log, log
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		running[slot] = cmd
		remaining++
		go func() { exits <- laneExit{slot, cmd.Wait()} }()
	}
	deadline := time.NewTimer(time.Until(start.Add(wall)))
	defer deadline.Stop()
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	var host stage6HostGuard
	var failures []string
	stop := func(reason string) {
		failures = append(failures, reason)
		fmt.Fprintln(hostLog, time.Now().UTC(), "stop:", reason)
		for _, cmd := range running {
			if cmd != nil {
				if err := cmd.Process.Signal(os.Interrupt); err != nil {
					fmt.Fprintln(hostLog, "signal:", err)
				}
			}
		}
	}
	var cpu time.Duration
	for remaining > 0 {
		select {
		case exit := <-exits:
			cmd := running[exit.slot]
			cpu += cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
			running[exit.slot] = nil
			remaining--
			if exit.err != nil && len(failures) == 0 {
				stop(fmt.Sprintf("slot %d: %v", exit.slot+1, exit.err))
			}
		case tick := <-ticker.C:
			if len(failures) != 0 {
				continue
			}
			observed := stage6Observation{wake: time.Since(tick)}
			if play {
				for i, cmd := range running {
					if cmd != nil {
						observed.lane(filepath.Join(base, fmt.Sprintf("slot-%d", i+1)), time.Now())
					}
				}
			}
			if err := host.sample(hostLog, play, observed); err != nil {
				stop(err.Error())
			}
		case <-deadline.C:
			if len(failures) == 0 {
				stop("shared host wall budget reached")
			}
		}
	}
	end := time.Now()
	if err := writeRunJSON(filepath.Join(base, phase+"-usage.json"), stage6Usage{start.UTC(), end.UTC(), end.Sub(start), cpu, failures}); err != nil {
		t.Fatal(err)
	}
	if len(failures) != 0 {
		t.Fatal(strings.Join(failures, "\n"))
	}
}
