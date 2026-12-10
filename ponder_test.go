package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/corentings/chess/v2"
	"github.com/philyawj/Pandafish/internal/rulesoracle"
)

// Run the hit callback at an actual node stop check, on the worker's
// goroutine. A synthetic clock can advance arbitrarily without scheduling
// sleeps or losing access to the live iteration.
type observedCancellation struct {
	context.Context
	check func()
}

func (c observedCancellation) Err() error {
	c.check()
	return c.Context.Err()
}

func TestPonderActiveHitContinuesSameWork(t *testing.T) {
	root := chess.NewGame().Position()
	start := time.Unix(0, 0)
	limits := goLimits{depth: 3}
	ctx := context.Background()
	base := iterativeSearchWithHistory(ctx, root, limits, timeBudget{}, start, newTable(), nil)
	first := iterativeSearch(ctx, root, goLimits{depth: 1}, timeBudget{}, start)
	budget := timeBudget{timed: true, soft: 7 * time.Millisecond, hard: 10 * time.Millisecond}
	at := start.Add(2 * time.Minute)
	hit := &ponderHit{ready: make(chan struct{}), budget: budget}
	session := &searchSession{hit: hit}
	table := newTable()
	worker := newSearcher(ctx, table, nil)
	worker.ponder = hit
	worker.now = func() time.Time { return at }
	var nodesAtHit uint64
	var historyAtHit *quietHistory
	worker.ctx = observedCancellation{Context: ctx, check: func() {
		if nodesAtHit == 0 && worker.nodes > first.metrics.Nodes+1 {
			if !worker.deadline.IsZero() || !worker.chargedAt.IsZero() {
				t.Fatal("clock charged before ponderhit")
			}
			nodesAtHit, historyAtHit = worker.nodes, worker.history
			session.ponderHit(at)
			session.ponderHit(at.Add(time.Second)) // Stray hit cannot extend the deadline.
		}
	}}
	got := worker.iterate(root, rootMoves(root, nil), limits.depth, budget, start)
	if nodesAtHit <= first.metrics.Nodes+1 || got.metrics.Nodes <= nodesAtHit || table.generation != 1 ||
		worker.history != historyAtHit || !worker.chargedAt.Equal(at) || !worker.deadline.Equal(at.Add(budget.hard)) {
		t.Fatalf("work continuity: hit nodes=%d final nodes=%d generation=%d charged=%v deadline=%v",
			nodesAtHit, got.metrics.Nodes, table.generation, worker.chargedAt, worker.deadline)
	}
	if got.move != base.move || got.score != base.score || got.depth != base.depth || got.metrics.Nodes != base.metrics.Nodes {
		t.Fatalf("hit changed exact work: got %+v, ordinary %+v", got, base)
	}
	if trace := got.metrics.PonderHit; trace == nil || trace.Generation != 1 || trace.Depth != 1 || trace.Nodes != nodesAtHit || trace.Parked {
		t.Fatalf("wrong recorded hit progress: %+v", trace)
	}
	t.Logf("generation=%d depth before=1, nodes before=%d, depth after=%d, nodes after=%d", table.generation, nodesAtHit, got.depth, got.metrics.Nodes)
}

func TestPonderControlledClockBoundaries(t *testing.T) {
	for _, position := range []string{"startpos", "startpos moves e2e4"} {
		game, err := parsePosition(strings.Fields(position))
		if err != nil {
			t.Fatal(err)
		}
		root := game.Position()
		history := repetitionHistory(game)
		ctx := context.Background()
		first := iterativeSearchWithHistory(ctx, root, goLimits{depth: 1}, timeBudget{}, time.Now(), newTable(), history)
		for remaining := range 11 {
			for _, inc := range []int{0, 5} {
				t.Run(fmt.Sprintf("%s/%d+%d", root.Turn(), remaining, inc), func(t *testing.T) {
					// Give the other side much more time to expose incorrect color selection.
					clocks := [2]int{1000, 1000}
					side := 0
					if root.Turn() == chess.Black {
						side = 1
					}
					clocks[side] = remaining
					limits, err := parseGo(strings.Fields(fmt.Sprintf("ponder wtime %d btime %d winc %d binc %d", clocks[0], clocks[1], inc, inc)))
					if err != nil {
						t.Fatal(err)
					}
					budget, err := limits.budget(root.Turn())
					if err != nil || !budget.timed || budget.hard > time.Duration(remaining)*time.Millisecond/2 {
						t.Fatalf("unsafe budget: %+v, %v", budget, err)
					}
					for _, immediate := range []bool{false, true} {
						at := time.Unix(0, 0).Add(time.Hour)
						table := newTable()
						hit := &ponderHit{ready: make(chan struct{}), budget: budget}
						session := &searchSession{hit: hit}
						worker := newSearcher(ctx, table, history)
						worker.ponder = hit
						worker.now = func() time.Time { return at.Add(budget.hard) }
						if immediate {
							session.ponderHit(at)
						}
						worker.ctx = observedCancellation{Context: ctx, check: func() {
							if session.hit != nil && worker.nodes > first.metrics.Nodes+1 {
								session.ponderHit(at)
							}
						}}
						result := worker.iterate(root, rootMoves(root, nil), 3, budget, at.Add(-time.Hour))
						if immediate && result.depth != 0 || !immediate && (result.depth != 1 || result.move != first.move) {
							t.Fatalf("immediate=%v: got %+v, completed result %+v", immediate, result, first)
						}
						if _, err := (chess.UCINotation{}).Decode(root, result.move); err != nil || table.generation != 1 ||
							!worker.deadline.Equal(at.Add(budget.hard)) || result.metrics.Reason != "deadline" {
							t.Fatalf("immediate=%v: got %+v, legal=%v, deadline=%v", immediate, result, err, worker.deadline)
						}
					}
				})
			}
		}
	}
}

func TestPonderWireRandomized(t *testing.T) {
	const seed = 2026120905
	random := rand.New(rand.NewPCG(seed, seed+1))
	const trials = 1000
	before := runtime.NumGoroutine()
	session := newUCISession(t)
	result := func(move string) {
		t.Helper()
		if got := session.read(); got != "bestmove "+move {
			t.Fatalf("got %q, want bestmove %s", got, move)
		}
	}
	ping := func() {
		t.Helper()
		session.send("isready")
		if got := session.read(); got != "readyok" {
			t.Fatalf("unexpected result at barrier: %q", got)
		}
	}
	for i := range trials {
		session.send("position startpos")
		if random.IntN(2) == 0 {
			session.send("setoption name Ponder value true")
		}
		session.send("go ponder depth 1 searchmoves e2e4")
		if random.IntN(2) == 0 {
			ping()
		}
		switch random.IntN(6) {
		case 0:
			session.send("ponderhit")
			session.send("ponderhit")
			result("e2e4")
		case 1:
			session.send("stop")
			session.send("stop")
			result("e2e4")
		case 2:
			// Miss: explicitly drain the predicted board, then replace it with
			// a board whose root cannot contain the old white move.
			session.send("stop")
			result("e2e4")
			session.send("position startpos moves d2d4")
			session.send("go depth 1 searchmoves d7d5")
			result("d7d5")
		case 3:
			session.send("position startpos moves e2e4")
			session.send("ponderhit")
			session.send("go depth 1 searchmoves e7e5")
			result("e7e5")
		case 4:
			session.send("ucinewgame")
			session.send("go depth 1 searchmoves g1f3")
			result("g1f3")
		case 5:
			session.send("go ponder infinite depth 1 searchmoves b1c3")
			session.send("ponderhit")
			ping()
			session.send("stop")
			result("b1c3")
		}
		session.send("ponderhit")
		session.send("stop")
		if random.IntN(2) == 0 {
			session.send("setoption name Ponder value false")
		}
		ping()
		if i == 0 {
			session.send("setoption name PONDER value invalid")
			ping()
		}
	}
	session.input.Close()
	select {
	case line, ok := <-session.lines:
		if ok {
			t.Fatalf("EOF emitted a result: %s", line)
		}
	case <-time.After(time.Second):
		t.Fatal("EOF left the engine or wire reader running")
	}
	after := runtime.NumGoroutine()
	if after > before+1 {
		t.Errorf("goroutines accumulated: before=%d after=%d", before, after)
	}
	t.Logf("passed %d sequences, PCG seeds %d and %d, goroutines before=%d after=%d", trials, seed, seed+1, before, after)
}

func TestPonderQuitAndEOF(t *testing.T) {
	for _, teardown := range []string{"quit", "EOF"} {
		for _, limit := range []string{"depth 1", "depth 64"} {
			t.Run(teardown+"/"+limit, func(t *testing.T) {
				s := newUCISession(t)
				s.send("go ponder " + limit)
				s.send("isready")
				if s.read() != "readyok" {
					t.Fatal("search wrote an early result")
				}
				if teardown == "quit" {
					s.send("quit")
				} else {
					s.input.Close()
				}
				select {
				case line, ok := <-s.lines:
					if ok {
						t.Fatalf("teardown emitted %s", line)
					}
				case <-time.After(time.Second):
					t.Fatal("teardown did not join the worker")
				}
			})
		}
	}
}

func TestPonderPredictions(t *testing.T) {
	tests := []struct {
		name, position, move, reply string
	}{
		{"normal", "startpos", "e2e4", ""},
		{"en passant", "fen 4k3/8/8/8/3p4/8/4P3/4K3 w - - 0 1", "e2e4", "d4e3"},
		{"promotion", "fen 4k3/8/8/8/8/8/p7/4K3 w - - 0 1", "e1f2", "a2a1q"},
	}
	var oracle *rulesoracle.Oracle
	if path := os.Getenv("PANDAFISH_STOCKFISH"); path != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		t.Cleanup(cancel)
		var err error
		oracle, err = rulesoracle.Open(ctx, path, os.Getenv("PANDAFISH_STOCKFISH_SHA256"))
		if err != nil {
			t.Fatal(err)
		}
		defer oracle.Close()
	}
	session := newUCISession(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			session.send("ucinewgame")
			session.send("position " + tc.position)
			session.send("go depth 2 searchmoves " + tc.move)
			got := strings.Fields(session.read())
			if len(got) != 4 || got[0] != "bestmove" || got[1] != tc.move || got[2] != "ponder" || tc.reply != "" && got[3] != tc.reply {
				t.Fatalf("unexpected prediction: %v", got)
			}
			position := tc.position + " moves " + got[1]
			if oracle != nil {
				independent, err := oracle.Inspect("position "+position, 1)
				if err != nil || independent.Moves[got[3]] == 0 {
					t.Fatalf("Stockfish legality for %v: %v", got, err)
				}
			}
			if _, err := parsePosition(strings.Fields(position + " " + got[3])); err != nil {
				t.Fatal(err)
			}
		})
	}
	session.send("position fen 7k/8/5KQ1/8/8/8/8/8 w - - 0 1")
	session.send("go depth 2 searchmoves g6g7")
	if got := session.read(); got != "bestmove g6g7" {
		t.Fatal(got)
	}
	session.send("position fen 7k/6Q1/5K2/8/8/8/8/8 b - - 0 1")
	session.send("go ponder depth 2")
	session.send("isready")
	if got := session.read(); got != "readyok" {
		t.Fatal(got)
	}
	session.send("ponderhit")
	if got := session.read(); got != "bestmove 0000" {
		t.Fatal(got)
	}
}

func TestPonderReplyHistoryAndTable(t *testing.T) {
	session := newUCISession(t)
	session.send("position startpos")
	session.send("go depth 2 searchmoves e2e4")
	if got := strings.Fields(session.read()); len(got) != 4 {
		t.Fatalf("initial iteration did not supply a reply: %v", got)
	}
	// The second search hits the equal-depth exact root-child score.
	// No move from that entry may be reported as freshly searched.
	session.send("go depth 2 searchmoves e2e4")
	if got := session.read(); got != "bestmove e2e4" {
		t.Fatalf("table-only score supplied a prediction: %v", got)
	}

	pieces := "fen r3k2r/pppppppp/8/8/8/8/PPPPPPPP/R3K2R w KQkq - 0 1"
	game, err := parsePosition(strings.Fields(pieces))
	if err != nil {
		t.Fatal(err)
	}
	child, err := parsePosition(strings.Fields(pieces + " moves e1g1"))
	if err != nil {
		t.Fatal(err)
	}
	castle, err := (chess.UCINotation{}).Decode(child.Position(), "e8c8")
	if err != nil || validatedReply(game, "e1g1", encodeMove(*castle)) != "e8c8" {
		t.Fatalf("castling prediction rejected: %v", err)
	}

	repetitions := strings.Repeat(" g1f3 g8f6 f3g1 f6g8", 3) + " g1f3 g8f6 f3g1"
	game, err = parsePosition(strings.Fields("startpos moves" + repetitions))
	if err != nil {
		t.Fatal(err)
	}
	// Make the return to the start position automatic fivefold repetition.
	claimed, err := (chess.UCINotation{}).Decode(chess.StartingPosition(), "e2e4")
	if err != nil {
		t.Fatal(err)
	}
	if reply := validatedReply(game, "f6g8", encodeMove(*claimed)); reply != "" {
		t.Fatalf("prediction %s passed an automatic repetition draw", reply)
	}
}
