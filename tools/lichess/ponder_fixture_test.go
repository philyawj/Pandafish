package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/philyawj/Pandafish/internal/rulesoracle"
	"github.com/philyawj/Pandafish/internal/telemetry"
)

// This fixture launches the unmodified, pinned external client. Its only
// service is a disposable loopback server; the child environment is explicit.
func TestActualClientPonder(t *testing.T) {
	python, client, engine := os.Getenv("PANDAFISH_FIXTURE_PYTHON"), os.Getenv("PANDAFISH_FIXTURE_CLIENT"), os.Getenv("PANDAFISH_PONDER_BIN")
	if python == "" || client == "" || engine == "" {
		t.Skip("set the pinned Python, lichess-bot checkout and engine paths")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	oracle, err := rulesoracle.Open(ctx, os.Getenv("PANDAFISH_STOCKFISH"), os.Getenv("PANDAFISH_STOCKFISH_SHA256"))
	if err != nil {
		t.Fatal(err)
	}
	defer oracle.Close()
	for _, enabled := range []bool{false, true} {
		t.Run(fmt.Sprintf("ponder=%t", enabled), func(t *testing.T) {
			runActualClient(t, ctx, python, client, engine, oracle, enabled)
		})
	}
}

type fixtureState struct {
	Type   string `json:"type"`
	Moves  string `json:"moves"`
	Status string `json:"status"`
	WTime  int    `json:"wtime"`
	BTime  int    `json:"btime"`
	WInc   int    `json:"winc"`
	BInc   int    `json:"binc"`
}

func runActualClient(t *testing.T, ctx context.Context, python, client, engine string, oracle *rulesoracle.Oracle, enabled bool) {
	t.Helper()
	dir := t.TempDir()
	if path := os.Getenv("PANDAFISH_FIXTURE_EVIDENCE"); path != "" {
		dir = filepath.Join(path, fmt.Sprintf("client-%t", enabled))
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	trace := filepath.Join(dir, "wire")
	const fixtureID = "Offline1"
	const gamePath = "/api/bot/game/"
	var reconnects atomic.Int32
	var finished atomic.Bool
	var history []string
	moves := make(chan string, 8)
	stream := make(chan chan fixtureState, 2)
	failures := make(chan string, 8)
	shutdown := make(chan struct{})

	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		switch r.URL.Path {
		case "/api/token/test":
			// The external client's startup checks require an entry for the
			// configured value, including an empty one. No token is used.
			reply(map[string]any{"": map[string]string{"scopes": "bot:play"}})
		case "/api/account":
			reply(map[string]string{"id": "offline", "username": "offline", "title": "BOT"})
		case "/api/account/playing":
			ongoing := []any{}
			if reconnects.Load() > 0 && !finished.Load() {
				ongoing = append(ongoing, map[string]any{"gameId": fixtureID, "speed": "blitz", "opponent": map[string]string{"username": "peer"}})
			}
			reply(map[string]any{"nowPlaying": ongoing})
		case "/api/stream/event":
			w.Header().Set("Content-Type", "application/x-ndjson")
			reply(map[string]any{"type": "gameStart", "game": map[string]any{"id": fixtureID, "opponent": map[string]string{"username": "peer"}}})
			w.(http.Flusher).Flush()
			select {
			case <-shutdown:
				// Wake the client's main queue after its signal handler marks it
				// terminated. The account stream normally supplies keepalives.
				_, _ = fmt.Fprintln(w)
				w.(http.Flusher).Flush()
			case <-r.Context().Done():
			}
			<-r.Context().Done()
		case gamePath + "stream/" + fixtureID:
			reconnects.Add(1)
			events := make(chan fixtureState, 2)
			select {
			case stream <- events:
			case <-r.Context().Done():
				return
			}
			w.Header().Set("Content-Type", "application/x-ndjson")
			for initial := true; ; initial = false {
				select {
				case state, ok := <-events:
					if !ok {
						return
					}
					if initial {
						reply(map[string]any{"type": "gameFull", "id": fixtureID, "createdAt": time.Now().UnixMilli(),
							"variant": map[string]string{"key": "standard", "name": "Standard"},
							"clock":   map[string]int{"initial": 10000, "increment": 100},
							"speed":   "blitz", "perf": map[string]string{"name": "Blitz"}, "initialFen": "startpos",
							"white": map[string]any{"name": "offline", "title": "BOT", "rating": 1500},
							"black": map[string]any{"name": "peer", "rating": 1500}, "state": state})
					} else {
						reply(state)
					}
					w.(http.Flusher).Flush()
				case <-r.Context().Done():
					return
				}
			}
		case gamePath + fixtureID + "/chat":
			reply(map[string]bool{"ok": true})
		default:
			if move, ok := strings.CutPrefix(r.URL.Path, gamePath+fixtureID+"/move/"); ok && r.Method == http.MethodPost {
				select {
				case moves <- move:
				case <-r.Context().Done():
					return
				}
				reply(map[string]bool{"ok": true})
				return
			}
			select {
			case failures <- r.Method + " " + r.URL.Path:
			default:
			}
			http.NotFound(w, r)
		}
	}))
	server.Listener = listener
	server.Start()
	defer server.Close()
	defer server.CloseClientConnections()

	config := fmt.Sprintf("token: ''\nurl: %q\nmove_overhead: 0\nengine:\n  dir: %q\n  name: %q\n  protocol: uci\n  ponder: %t\nchallenge:\n  concurrency: 1\n  variants: [standard]\n",
		server.URL, filepath.Dir(engine), filepath.Base(engine), enabled)
	if err := os.WriteFile(filepath.Join(dir, "fixture.yml"), []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	log, err := os.Create(filepath.Join(dir, "client.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	cmd := exec.CommandContext(ctx, python, filepath.Join(client, "lichess-bot.py"), "--config", "fixture.yml", "--disable_auto_logging", "-v")
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = log, log
	cmd.Env = []string{"PATH=/usr/bin:/bin", "PYTHONDONTWRITEBYTECODE=1", telemetry.Environment + "=" + trace}
	switch profile := os.Getenv("PANDAFISH_TEST_RUNTIME_PROFILE"); profile {
	case "":
		cmd.Env = append(cmd.Env, "GOMAXPROCS=1")
	case "default":
	case "2":
		cmd.Env = append(cmd.Env, "GOMAXPROCS=2")
	default:
		t.Fatalf("unknown offline client runtime profile %q", profile)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	defer func() {
		if err := cmd.Process.Signal(os.Interrupt); err != nil && err != os.ErrProcessDone {
			t.Error(err)
		}
		close(shutdown)
		select {
		case err := <-exited:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()
			<-exited
			t.Error("external client did not exit on interrupt")
		}
	}()
	wait := func() chan fixtureState {
		t.Helper()
		select {
		case events := <-stream:
			return events
		case path := <-failures:
			t.Fatalf("unexpected offline endpoint %s", path)
		case <-time.After(10 * time.Second):
			t.Fatalf("no game stream; see %s", log.Name())
		}
		return nil
	}
	state := func(status string) fixtureState {
		return fixtureState{"gameState", strings.Join(history, " "), status, 10000, 11000, 100, 120}
	}
	legal := func() map[string]uint64 {
		t.Helper()
		board, err := oracle.Inspect("position startpos moves "+strings.Join(history, " "), 1)
		if err != nil {
			t.Fatal(err)
		}
		return board.Moves
	}
	add := func(move string) {
		t.Helper()
		if legal()[move] == 0 {
			t.Fatalf("Stockfish rejected %s after %v", move, history)
		}
		history = append(history, move)
	}
	other := func(exclude string) string {
		var choices []string
		for move := range legal() {
			if move != exclude {
				choices = append(choices, move)
			}
		}
		slices.Sort(choices)
		if len(choices) == 0 {
			t.Fatal("no legal fixture alternative")
		}
		return choices[0]
	}
	receive := func() {
		t.Helper()
		select {
		case move := <-moves:
			add(move)
		case path := <-failures:
			t.Fatalf("unexpected offline endpoint %s", path)
		case <-time.After(18 * time.Second):
			t.Fatalf("no move; see %s", log.Name())
		}
	}
	events := wait()
	events <- state("started")
	receive()
	firstWire := fixtureWire(t, trace, "bestmove "+history[0])
	if !slices.ContainsFunc(firstWire, func(line string) bool {
		return strings.HasPrefix(line, "go ") && strings.Contains(line, " movetime 10000")
	}) || slices.ContainsFunc(firstWire, isPonderGo) {
		t.Fatalf("first turn did not take the fixed-time, ponder-off lane: %q", firstWire)
	}
	add(other(""))
	events <- state("started")
	receive()
	second := fixtureWire(t, trace, "bestmove "+history[len(history)-1])
	clockedAt := slices.IndexFunc(second, fixtureClocks)
	if clockedAt < 0 || slices.ContainsFunc(second[:clockedAt], isPonderGo) {
		t.Fatalf("first-turn no-ponder or subsequent clock propagation failed: %q", second)
	}
	if enabled {
		prediction := func() string {
			t.Helper()
			prefix := "bestmove " + history[len(history)-1] + " ponder "
			wire := fixtureWire(t, trace, "go ponder")
			for i := len(wire) - 1; i >= 0; i-- {
				if move, ok := strings.CutPrefix(wire[i], prefix); ok {
					position := "position startpos moves " + strings.Join(history, " ") + " " + move
					// The external Python chess protocol subtracts elapsed own
					// time and credits increments when arming the prediction.
					wire = fixtureWireAfter(t, trace, "go ponder wtime", position)
					at := slices.Index(wire, position)
					if !slices.ContainsFunc(wire[at+1:], func(line string) bool {
						return isPonderGo(line) && strings.Contains(line, " btime 11120 winc 100 binc 120")
					}) {
						t.Fatalf("missing increment-adjusted ponder clock: %v", wire)
					}
					return move
				}
			}
			t.Fatalf("no prediction for %v in %v", history, wire)
			return ""
		}
		add(prediction())
		events <- state("started")
		receive()
		wire := fixtureWire(t, trace, "ponderhit")
		if !slices.Contains(wire, "ponderhit") {
			t.Fatal("no wire hit")
		}

		miss := prediction()
		add(other(miss))
		close(events) // Drop the stream while speculative work is active.
		events = wait()
		events <- state("started") // Reconstruct the real game on reconnect.
		receive()
		wire = fixtureWire(t, trace, "bestmove "+history[len(history)-1])
		actual := "position startpos moves " + strings.Join(history[:len(history)-1], " ")
		actualAt := slices.Index(wire, actual)
		stopAt := -1
		for i, line := range slices.Backward(wire) {
			if line == "stop" {
				stopAt = i
				break
			}
		}
		if stopAt < 0 || actualAt <= stopAt || !slices.ContainsFunc(wire[stopAt+1:actualAt], func(line string) bool {
			return strings.HasPrefix(line, "bestmove ")
		}) || !slices.ContainsFunc(wire[actualAt+1:], fixtureClocks) {
			t.Fatalf("miss did not stop, drain and replace with clocked actual history: %q", wire)
		}
	} else {
		wire := fixtureWire(t, trace, "bestmove "+history[len(history)-1])
		if slices.ContainsFunc(wire, isPonderGo) || !slices.ContainsFunc(wire, fixtureClocks) {
			t.Fatalf("ponder-off or clock propagation failed: %q", wire)
		}
	}
	finished.Store(true)
	events <- state("aborted")
	close(events)
	wire := fixtureWire(t, trace, "exit ok")
	if !slices.Contains(wire, "quit") || !enabled && slices.ContainsFunc(wire, isPonderGo) {
		t.Fatalf("unexpected teardown or default-off search: %q", wire)
	}
	select {
	case move := <-moves:
		t.Fatalf("stale move reached offline service: %s", move)
	case path := <-failures:
		t.Fatalf("unexpected offline endpoint %s", path)
	default:
	}
	t.Logf("enabled=%t streams=%d independently legal plies=%d history=%s", enabled, reconnects.Load(), len(history), strings.Join(history, " "))
}

func isPonderGo(line string) bool { return strings.HasPrefix(line, "go ponder") }

func fixtureClocks(line string) bool {
	fields := strings.Fields(line)
	clock := func(key string) int {
		i := slices.Index(fields, key)
		if i < 0 || i+1 >= len(fields) {
			return -1
		}
		n, err := strconv.Atoi(fields[i+1])
		if err != nil {
			return -1
		}
		return n
	}
	wtime := clock("wtime")
	return strings.HasPrefix(line, "go ") && wtime >= 9900 && wtime <= 10000 &&
		clock("btime") == 11000 && clock("winc") == 100 && clock("binc") == 120
}

func fixtureWire(t *testing.T, dir, prefix string) []string {
	t.Helper()
	return fixtureWireAfter(t, dir, prefix, "")
}

func fixtureWireAfter(t *testing.T, dir, prefix, after string) []string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		files, _ := filepath.Glob(filepath.Join(dir, "engine-*.jsonl"))
		for _, name := range files {
			f, err := os.Open(name)
			if err != nil {
				t.Fatal(err)
			}
			scanner := bufio.NewScanner(f)
			var lines []string
			active := false
			for scanner.Scan() {
				var event telemetry.Event
				if json.Unmarshal(scanner.Bytes(), &event) == nil {
					line := strings.TrimSpace(event.Line)
					switch event.Kind {
					case "in", "out":
						lines = append(lines, line)
						active = active || strings.HasPrefix(line, "go ")
					case "exit":
						lines = append(lines, "exit "+line)
					}
				}
			}
			f.Close()
			index := slices.Index(lines, after)
			if active && (after == "" || index >= 0) && slices.ContainsFunc(lines[index+1:], func(line string) bool {
				return strings.HasPrefix(line, prefix)
			}) {
				return lines
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("missing %q in %s", prefix, dir)
	return nil
}
