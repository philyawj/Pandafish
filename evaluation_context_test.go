package main

import (
	"testing"

	"github.com/corentings/chess/v2"
)

func TestEvaluationPawnControlAgainstSquareGeometry(t *testing.T) {
	for side := 0; side < 2; side++ {
		for from := 0; from < 64; from++ {
			pawn := uint64(1) << (63 - from)
			attacks := evaluationPawnAttacks(pawn, side)
			for to := 0; to < 64; to++ {
				want := exchangeGeometry.pawns[chess.Color(side+1)][to]&pawn != 0
				got := attacks&(uint64(1)<<(63-to)) != 0
				if got != want {
					t.Fatalf("side %d pawn %d attacks %d: got %v, want %v", side, from, to, got, want)
				}
			}
		}
	}
}

func TestContextualEvaluationWitnesses(t *testing.T) {
	for _, c := range []struct {
		name, better, worse string
		phase               int
	}{
		{"open rook file", "4k3/8/7p/8/8/8/P7/4K2R w - - 0 1", "4k3/8/p7/8/8/8/7P/4K2R w - - 0 1", 24},
		{"front passed pawn", "4k3/p7/8/4P3/8/8/8/4K3 w - - 0 1", "4k3/3p4/8/4P3/8/8/8/4K3 w - - 0 1", 0},
		{"pawn shield", "r3k3/pp6/8/8/8/8/5PPP/5RK1 w - - 0 1", "r3k3/pp6/8/8/6P1/8/5P1P/5RK1 w - - 0 1", 24},
	} {
		t.Run(c.name, func(t *testing.T) {
			score := func(fen string) int {
				p := evalFEN(t, fen)
				_, context := positionalEvaluation(p.Board(), p.Board().EvaluationPieces(), c.phase)
				return context
			}
			if good, bad := score(c.better), score(c.worse); good <= bad {
				t.Fatalf("matched contextual scores %d and %d", good, bad)
			}
		})
	}
}
