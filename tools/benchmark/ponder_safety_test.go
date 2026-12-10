package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/philyawj/Pandafish/internal/rulesoracle"
)

func requirePonderBinary(t *testing.T) string {
	t.Helper()
	path := os.Getenv("PANDAFISH_PONDER_BIN")
	if path == "" {
		t.Skip("set PANDAFISH_PONDER_BIN to run native Stage 5 safety fixtures")
	}
	return path
}

func sendPonderFixture(t *testing.T, e *engine, command string) {
	t.Helper()
	if err := e.send(time.Now().Add(time.Second), command); err != nil {
		t.Fatal(err)
	}
}

func readPonderFixture(t *testing.T, e *engine, prefix string, deadline time.Time) uciLine {
	t.Helper()
	for {
		line, err := e.nextLine(deadline)
		if err != nil {
			t.Fatalf("%s: %v (%s)", prefix, err, line.text)
		}
		if strings.HasPrefix(line.text, prefix) {
			return line
		}
		// The final info lines may precede bestmove. Any other line is a
		// protocol error, including bestmove during a readiness barrier.
		if !strings.HasPrefix(line.text, "info ") {
			t.Fatalf("waiting for %s, received %s", prefix, line.text)
		}
	}
}

func TestPonderNativeLatency(t *testing.T) {
	path := requirePonderBinary(t)
	for _, contender := range []bool{false, true} {
		t.Run(fmt.Sprintf("contended=%t", contender), func(t *testing.T) {
			e, err := startEngine(path, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { checkPonderExit(t, e) }()
			if contender {
				competitor, err := startEngine(path, nil)
				if err != nil {
					t.Fatal(err)
				}
				defer func() { checkPonderExit(t, competitor) }()
				sendPonderFixture(t, competitor, "go infinite")
				time.Sleep(50 * time.Millisecond)
			}

			var ping, stop []time.Duration
			for i := range 200 {
				if i%2 == 0 {
					sendPonderFixture(t, e, "go ponder depth 1 searchmoves e2e4")
				} else {
					sendPonderFixture(t, e, "go ponder searchmoves e2e4")
				}
				time.Sleep(3 * time.Millisecond)
				at := time.Now()
				sendPonderFixture(t, e, "isready")
				ping = append(ping, readPonderFixture(t, e, "readyok", at.Add(time.Second)).at.Sub(at))
				at = time.Now()
				sendPonderFixture(t, e, "stop")
				line := readPonderFixture(t, e, "bestmove e2e4", at.Add(time.Second))
				stop = append(stop, line.at.Sub(at))
				sendPonderFixture(t, e, "isready")
				readPonderFixture(t, e, "readyok", time.Now().Add(time.Second))
			}
			threshold := 50 * time.Millisecond
			if contender {
				threshold = 100 * time.Millisecond
			}
			for i, times := range [][]time.Duration{ping, stop} {
				slices.Sort(times)
				p99 := durationQuantile(times, .99)
				name := []string{"ping", "stop"}[i]
				t.Logf("%s n=%d p50=%v p95=%v p99=%v max=%v", name, len(times), durationQuantile(times, .50),
					durationQuantile(times, .95), p99, times[len(times)-1])
				if p99 >= threshold {
					t.Errorf("%s p99 exceeds %v", name, threshold)
				}
			}
		})
	}
}

func checkPonderExit(t *testing.T, e *engine) {
	t.Helper()
	if p := e.close(); p.Forced || p.Exit != "exit status 0" {
		t.Errorf("engine exit: %+v", p)
	}
}

func TestPonderNativeResourceUse(t *testing.T) {
	path := requirePonderBinary(t)
	e, err := startEngine(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { checkPonderExit(t, e) }()
	start := samplePonderProcess(t, e)
	t.Logf("baseline rss=%d KiB", start.rss)
	for _, mode := range []struct {
		name, command string
	}{
		{"idle", ""},
		{"active", "go ponder"},
		{"parked", "go ponder depth 1 searchmoves e2e4"},
	} {
		if mode.command != "" {
			sendPonderFixture(t, e, mode.command)
			time.Sleep(100 * time.Millisecond)
		}
		start := samplePonderProcess(t, e)
		at := time.Now()
		var end ponderProcessSample
		peak := start.rss
		for range 10 {
			time.Sleep(time.Second)
			end = samplePonderProcess(t, e)
			peak = max(peak, end.rss)
		}
		core := 100 * float64(end.cpu-start.cpu) / time.Since(at).Seconds()
		t.Logf("%s wall=%v cpu=%.3f core-percent=%.3f peak-rss=%d KiB",
			mode.name, time.Since(at), end.cpu-start.cpu, core, peak)
		if peak > 64<<10 || mode.name != "active" && core >= 1 || mode.name == "active" && core < 20 {
			t.Errorf("unexpected %s resource sample", mode.name)
		}
		if mode.command != "" {
			sendPonderFixture(t, e, "stop")
			readPonderFixture(t, e, "bestmove ", time.Now().Add(time.Second))
		}
	}
}

type ponderProcessSample struct {
	cpu float64
	rss int
}

func samplePonderProcess(t *testing.T, e *engine) ponderProcessSample {
	t.Helper()
	out, err := exec.Command("ps", "-o", "time=", "-o", "rss=", "-p", strconv.Itoa(e.cmd.Process.Pid)).Output()
	fields := strings.Fields(string(out))
	if err != nil || len(fields) != 2 {
		t.Fatalf("process resource sample %q: %v", out, err)
	}
	var cpu float64
	for _, part := range strings.Split(fields[0], ":") {
		n, err := strconv.ParseFloat(part, 64)
		if err != nil {
			t.Fatal(err)
		}
		cpu = cpu*60 + n
	}
	rss, err := strconv.Atoi(fields[1])
	if err != nil || rss <= 0 {
		t.Fatalf("process RSS %q: %v", fields[1], err)
	}
	return ponderProcessSample{cpu: cpu, rss: rss}
}

func TestPonderNativeClocks(t *testing.T) {
	path := requirePonderBinary(t)
	runtimeProfile := os.Getenv("PANDAFISH_TEST_RUNTIME_PROFILE")
	switch runtimeProfile {
	case "":
	case "default":
		if _, present := os.LookupEnv("GOMAXPROCS"); present {
			t.Fatal("deployment-default clock fixture requires GOMAXPROCS to be unset")
		}
	case "2":
		t.Setenv("GOMAXPROCS", "2")
	default:
		t.Fatalf("unknown native clock runtime profile %q", runtimeProfile)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	o, err := rulesoracle.Open(ctx, os.Getenv("PANDAFISH_STOCKFISH"), os.Getenv("PANDAFISH_STOCKFISH_SHA256"))
	if err != nil {
		t.Fatal(err)
	}
	defer o.Close()
	for _, profile := range []struct {
		name        string
		base, inc   time.Duration
		engineTurns int
	}{
		{"3+2", 3 * time.Minute, 2 * time.Second, 4},
		{"5+0.05", 5 * time.Second, 50 * time.Millisecond, 10},
	} {
		for _, enabled := range []bool{false, true} {
			for side := range 2 {
				t.Run(fmt.Sprintf("%s/ponder=%t/side=%d", profile.name, enabled, side), func(t *testing.T) {
					practicalPonderClock(t, ctx, path, o, side, profile.base, profile.inc, profile.engineTurns, enabled, runtimeProfile == "")
				})
			}
		}
	}
}

func practicalPonderClock(t *testing.T, ctx context.Context, path string, o *rulesoracle.Oracle, side int, base, inc time.Duration, turns int, enabled, oneProcessor bool) {
	e, _, err := launchEngine(ctx, path, map[string]string{"Ponder": strconv.FormatBool(enabled)}, oneProcessor)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { checkPonderExit(t, e) }()
	clocks := [2]time.Duration{base, base}
	var history []string
	if side == 1 {
		history = append(history, "e2e4")
	}
	command := func(ponder bool) string {
		prefix := "go"
		if ponder {
			prefix += " ponder"
		}
		return fmt.Sprintf("%s wtime %d btime %d winc %d binc %d", prefix,
			clocks[0].Milliseconds(), clocks[1].Milliseconds(), inc.Milliseconds(), inc.Milliseconds())
	}
	position := func(moves []string) string {
		return "position startpos moves " + strings.Join(moves, " ")
	}
	legal := func(moves []string) map[string]uint64 {
		t.Helper()
		board, err := o.Inspect(position(moves), 1)
		if err != nil {
			t.Fatal(err)
		}
		return board.Moves
	}
	margin, maxMove := base, time.Duration(0)
	hit := false
	var hits, misses int
	for i := range turns {
		started := time.Now()
		var reply moveReply
		if hit {
			deadline := started.Add(clocks[side])
			if err := e.send(deadline, "ponderhit"); err != nil {
				t.Fatal(err)
			}
			line := readPonderFixture(t, e, "bestmove ", deadline)
			fields := strings.Fields(line.text)
			reply = moveReply{move: fields[1], raw: line.text, elapsed: line.at.Sub(started)}
			hits++
		} else {
			reply, err = e.search(history, command(false), clocks[side])
			if err != nil {
				t.Fatalf("clocked turn %d: %v", i, err)
			}
		}
		if left := clocks[side] - reply.elapsed; left <= 0 {
			t.Fatalf("flag on turn %d: %v", i, left)
		}
		margin = min(margin, clocks[side]-reply.elapsed)
		maxMove = max(maxMove, reply.elapsed)
		clocks[side] += inc - reply.elapsed
		if legal(history)[reply.move] == 0 {
			t.Fatalf("illegal bestmove %q after %v", reply.raw, history)
		}
		history = append(history, reply.move)
		if i+1 == turns {
			break
		}
		peerStarted := time.Now()
		replies := legal(history)
		fields := strings.Fields(reply.raw)
		predicted := ""
		if len(fields) == 4 {
			predicted = fields[3]
			if replies[predicted] == 0 {
				t.Fatalf("illegal prediction %q after %v", reply.raw, history)
			}
		}
		hit = enabled && predicted != "" && i%2 == 0
		if enabled && predicted != "" {
			predictedHistory := append(slices.Clone(history), predicted)
			sendPonderFixture(t, e, position(predictedHistory)+"\n"+command(true))
		}
		time.Sleep(40 * time.Millisecond)
		opponentMove := predicted
		// The deployment control can follow a legal prediction because it
		// has no active ponder search to miss. This also avoids the synthetic
		// peer's repeated rook moves and early mate in the initial run.
		followPrediction := !oneProcessor && !enabled && predicted != ""
		if !hit && !followPrediction {
			var choices []string
			for move := range replies {
				if move != predicted {
					choices = append(choices, move)
				}
			}
			slices.Sort(choices)
			if len(choices) == 0 {
				t.Fatal("clock fixture terminated before prescribed turns")
			}
			opponentMove = choices[0]
			if enabled && predicted != "" {
				sendPonderFixture(t, e, "stop")
				drained := strings.Fields(readPonderFixture(t, e, "bestmove ", time.Now().Add(time.Second)).text)
				predictedLegal := legal(append(slices.Clone(history), predicted))
				if len(predictedLegal) != 0 && predictedLegal[drained[1]] == 0 {
					t.Fatalf("illegal drained move %q", drained)
				}
				misses++
			}
		}
		elapsed := time.Since(peerStarted)
		if left := clocks[1-side] - elapsed; left <= 0 {
			t.Fatalf("fixture peer flagged on turn %d", i)
		}
		clocks[1-side] += inc - elapsed
		history = append(history, opponentMove)
	}
	if enabled && (hits == 0 || misses == 0) {
		t.Errorf("clock fixture missed required hit/miss transitions: %d/%d", hits, misses)
	}
	t.Logf("turns=%d hits=%d misses=%d minimum pre-increment margin=%v maximum move=%v history=%s",
		turns, hits, misses, margin, maxMove, strings.Join(history, " "))
}
