package main

import (
	"testing"

	"github.com/corentings/chess/v2"
)

func TestQuietHistoryPreservesTiesAndColorIsolation(t *testing.T) {
	p := chess.StartingPosition()
	quiet := make([]chess.Move, 0, 3)
	for _, to := range []chess.Square{chess.A3, chess.C3} {
		move, ok := p.LookupSearchMove(chess.B1, to, chess.NoPieceType)
		if !ok {
			t.Fatal("missing knight fixture")
		}
		quiet = append(quiet, move)
	}
	pawn, ok := p.LookupSearchMove(chess.E2, chess.E4, chess.NoPieceType)
	if !ok {
		t.Fatal("missing pawn fixture")
	}
	quiet = append(quiet, pawn)
	first, second, trained := encodeMove(quiet[0]), encodeMove(quiet[1]), encodeMove(pawn)
	var history quietHistory
	for range 512 {
		history.remember(chess.White, pawn, 12)
	}
	if score := history.forColor(chess.White)[pawn.S1()][pawn.S2()]; score != 2048 {
		t.Fatalf("quiet history saturated at %d", score)
	}
	history.order(chess.Black, quiet)
	if encodeMove(quiet[0]) != first || encodeMove(quiet[1]) != second || encodeMove(quiet[2]) != trained {
		t.Fatal("white cutoff history changed Black's order")
	}
	history.order(chess.White, quiet)
	if encodeMove(quiet[0]) != trained || encodeMove(quiet[1]) != first || encodeMove(quiet[2]) != second {
		t.Fatal("history changed untrained tie order")
	}
}

func TestReducedQuietFailureDoesNotCacheFullDepthUpper(t *testing.T) {
	p := chess.StartingPosition()
	key := repetitionToken(p.RepetitionHash(), 1)
	const depth, alpha, beta = 3, 600, 601
	exact := searcher{table: newTable()}
	if score, complete := exact.search(p, depth, alpha, beta, false); !complete || score > alpha {
		t.Fatalf("invalid fail-low fixture: score %d, complete %t", score, complete)
	}
	entry, hit := exact.table.probe(p, key)
	if !hit || entry.depth != depth || entry.bound != upperBound {
		t.Fatal("full-depth upper-bound assertion did not exercise the table")
	}
	selective := searcher{table: newTable(), history: new(quietHistory)}
	if score, complete := selective.search(p, depth, alpha, beta, false); !complete || score > alpha {
		t.Fatalf("selective scout: score %d, complete %t", score, complete)
	}
	entry, hit = selective.table.probe(p, key)
	if hit && entry.depth == depth && entry.bound == upperBound {
		t.Fatal("reduced fail-low cached as an upper bound at full depth")
	}
	if selective.nodes >= exact.nodes {
		t.Fatal("fixture failed to activate useful reductions")
	}
}
