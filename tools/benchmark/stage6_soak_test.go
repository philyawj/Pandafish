//go:build stage6qualification

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/philyawj/Pandafish/internal/telemetry"
)

// Ten cycles of four 45-second phases. One engine process spans all cycles.
// The second single-worker engine runs continuously in the final five cycles.
func TestStage6NativeSoak(t *testing.T) {
	root := stage6Root(t)
	path := requirePonderBinary(t)
	stage6RequireDigest(t, path, stage6RCSHA)
	evidence := os.Getenv("PANDAFISH_STAGE6_SOAK_EVIDENCE")
	if evidence == "" {
		evidence = filepath.Join(root, "receipts")
	} else if !filepath.IsAbs(evidence) {
		t.Fatal("PANDAFISH_STAGE6_SOAK_EVIDENCE must be absolute")
	}
	f, err := os.OpenFile(filepath.Join(evidence, "soak.jsonl"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	hostLog, err := os.OpenFile(filepath.Join(evidence, "soak-host.txt"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer hostLog.Close()
	if err := stage6Preflight(hostLog, true); err != nil {
		t.Fatal(err)
	}
	var host stage6HostGuard
	enc := json.NewEncoder(f)
	save := func(record any) {
		if err := enc.Encode(record); err != nil {
			t.Fatal(err)
		}
		if err := f.Sync(); err != nil {
			t.Fatal(err)
		}
	}
	open := func() *engine {
		e, err := startEngine(path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if e.name != "Pandafish v2.0-rc1" || !slices.Contains(e.log.Identity, "option name Ponder type check default false") {
			e.close()
			t.Fatal("unexpected native engine handshake")
		}
		return e
	}
	debug := os.Getenv("GODEBUG")
	traceEnv := os.Getenv(telemetry.Environment)
	traceDir := filepath.Join(evidence, "soak-wire")
	if err := os.Mkdir(traceDir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GODEBUG", "scheddetail=1,schedtrace=120000")
	t.Setenv(telemetry.Environment, traceDir)
	e := open()
	t.Setenv("GODEBUG", debug)
	t.Setenv(telemetry.Environment, traceEnv)
	wires, err := filepath.Glob(filepath.Join(traceDir, fmt.Sprintf("engine-%d-*.jsonl", e.cmd.Process.Pid)))
	if err != nil || len(wires) != 1 {
		e.close()
		t.Fatalf("expected one native engine trace: %v", err)
	}
	defer func() {
		p := e.close()
		save(p)
		counts := soakGoroutineCounts(p.Stderr)
		save(counts)
		if len(counts) < 15 || counts[len(counts)-1].ElapsedMS < 1680000 {
			t.Error("native goroutine samples did not cover the sustained soak")
		}
		for _, sample := range counts {
			if sample.Live > 16 {
				t.Errorf("native goroutine count exceeded stability bound: %+v", sample)
			}
		}
		if p.Forced || p.Exit != "exit status 0" {
			t.Errorf("engine soak exit: %+v", p)
		}
	}()
	var pings [2][]time.Duration
	var stops [2][]time.Duration
	for cycle := range 10 {
		lane := cycle / 5
		if cycle == 5 {
			competitor := open()
			defer func() {
				p := competitor.close()
				save(p)
				if p.Forced || p.Exit != "exit status 0" {
					t.Errorf("contention engine exit: %+v", p)
				}
			}()
			sendPonderFixture(t, competitor, "go infinite")
		}
		sendPonderFixture(t, e, "ucinewgame")
		sendPonderFixture(t, e, "position startpos")
		for _, phase := range []struct{ name, command, end string }{
			{"idle", "", ""},
			{"ordinary", "go infinite searchmoves e2e4", "stop"},
			{"ponder", "go ponder movetime 100 searchmoves e2e4", "ponderhit"},
			{"parked", "go ponder depth 1 searchmoves e2e4", "replace"},
		} {
			if phase.command != "" {
				sendPonderFixture(t, e, phase.command)
				if phase.name == "parked" {
					time.Sleep(100 * time.Millisecond)
				}
			}
			type mark struct {
				Cycle, PID, RSSKiB int
				Contended          bool
				Phase              string
				Wall, Ping         time.Duration
				CPUSeconds         float64
			}
			started := time.Now()
			initial := samplePonderProcess(t, e)
			m := mark{Cycle: cycle + 1, PID: e.cmd.Process.Pid, RSSKiB: initial.rss, Contended: lane == 1, Phase: phase.name, CPUSeconds: initial.cpu}
			save(m)
			for second := 5; second <= 45; second += 5 {
				target := started.Add(time.Duration(second) * time.Second)
				time.Sleep(time.Until(target))
				wake := time.Since(target)
				measured := samplePonderProcess(t, e)
				at := time.Now()
				sendPonderFixture(t, e, "isready")
				m.Ping = readSoakResponse(t, e, "readyok").at.Sub(at)
				if second%15 == 0 {
					if err := host.sample(hostLog, true, stage6Observation{wake: max(wake, m.Ping)}); err != nil {
						t.Fatal(err)
					}
				}
				pings[lane] = append(pings[lane], m.Ping)
				m.Wall, m.RSSKiB, m.CPUSeconds = time.Since(started), measured.rss, measured.cpu
				save(m)
				if m.RSSKiB > 64*1024 {
					t.Fatalf("%s RSS exceeds 64 MiB", phase.name)
				}
			}
			corePercent := 100 * (m.CPUSeconds - initial.cpu) / m.Wall.Seconds()
			if phase.name == "idle" || phase.name == "parked" {
				if corePercent >= 1 {
					t.Errorf("cycle %d %s CPU %.2f%%, expected below 1%% of one core", cycle+1, phase.name, corePercent)
				}
			} else if corePercent < 20 {
				t.Errorf("cycle %d %s activity %.2f%% CPU", cycle+1, phase.name, corePercent)
			}
			switch phase.end {
			case "replace":
				sendPonderFixture(t, e, "position startpos moves d2d4")
			case "stop", "ponderhit":
				at := time.Now()
				sendPonderFixture(t, e, phase.end)
				response := readSoakResponse(t, e, "bestmove e2e4")
				latency := response.at.Sub(at)
				wire := readSoakWire(t, wires[0], phase.end)
				if phase.end == "stop" {
					stops[lane] = append(stops[lane], latency)
				}
				save(struct {
					Cycle                                    int
					Command                                  string
					Latency, ToHandler, ToBestmove, ToReader time.Duration
					Search                                   telemetry.Metrics
				}{cycle + 1, phase.end, latency, wire.in.Sub(at), wire.out.Sub(wire.in), response.at.Sub(wire.out), wire.metrics})
			}
			sendPonderFixture(t, e, "isready")
			readSoakResponse(t, e, "readyok")
		}
	}
	for lane := range pings {
		limit := time.Duration(50*(lane+1)) * time.Millisecond
		for name, samples := range map[string][]time.Duration{"ping": pings[lane], "stop": stops[lane]} {
			slices.Sort(samples)
			p99 := durationQuantile(samples, .99)
			t.Logf("contended=%t %s n=%d p99=%v max=%v", lane == 1, name, len(samples), p99, samples[len(samples)-1])
			if p99 >= limit {
				t.Errorf("contended=%t %s p99 %v exceeds limit %v", lane == 1, name, p99, limit)
			}
		}
	}
}

type soakGoroutines struct {
	ElapsedMS int
	Live      int
}

func soakGoroutineCounts(stderr string) []soakGoroutines {
	var counts []soakGoroutines
	for _, line := range strings.Split(stderr, "\n") {
		line = strings.TrimSpace(line)
		if line, ok := strings.CutPrefix(line, "SCHED "); ok {
			ms, _, found := strings.Cut(line, "ms:")
			elapsed, err := strconv.Atoi(ms)
			if found && err == nil {
				counts = append(counts, soakGoroutines{ElapsedMS: elapsed})
			}
			continue
		}
		g, status, found := strings.Cut(line, ": status=")
		if len(counts) == 0 || !found || !strings.HasPrefix(g, "G") {
			continue
		}
		if _, err := strconv.Atoi(g[1:]); err == nil && !strings.HasPrefix(status, "6(") && !strings.HasPrefix(status, "6 ") {
			counts[len(counts)-1].Live++
		}
	}
	return counts
}

type soakWireSample struct {
	in, out time.Time
	metrics telemetry.Metrics
}

// The tournament pipe observer intentionally discards UCI info lines. Read
// the native recorder after the bestmove has already been timed on the pipe.
func readSoakWire(t *testing.T, path, command string) soakWireSample {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var result soakWireSample
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var event telemetry.Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			t.Fatal(err)
		}
		if event.Kind == "in" && event.Line == command {
			result = soakWireSample{in: event.Time}
		}
		if !result.in.IsZero() && event.Kind == "out" {
			if raw, ok := strings.CutPrefix(event.Line, telemetry.Prefix); ok && json.Unmarshal([]byte(raw), &result.metrics) != nil {
				t.Fatal("invalid native search telemetry")
			}
			if strings.HasPrefix(event.Line, "bestmove ") {
				result.out = event.Time
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if result.in.IsZero() || result.out.Before(result.in) || result.metrics.Nodes == 0 {
		t.Fatalf("missing native %s timestamps or search work: %+v", command, result)
	}
	return result
}

func readSoakResponse(t *testing.T, e *engine, prefix string) uciLine {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for {
		line, err := e.nextLine(deadline)
		if err != nil {
			t.Fatalf("soak response %s: %v", prefix, err)
		}
		if line.text == prefix || strings.HasPrefix(line.text, prefix+" ponder ") {
			return line
		}
		if !strings.HasPrefix(line.text, "info ") {
			t.Fatalf("soak response %s: unexpected line %q", prefix, line.text)
		}
	}
}
