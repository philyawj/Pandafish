package main

import (
	"math/bits"
	"math/rand/v2"
	"testing"

	"github.com/corentings/chess/v2"
)

func referencePassedPawnScore(position *chess.Position, perspective chess.Color) int {
	board := position.Board()
	phase, scaled := 0, 0
	for sq := chess.A1; sq <= chess.H8; sq++ {
		phase += phaseWeight(board.Piece(sq).Type())
	}
	phase = min(24, phase)
	for sq := chess.A1; sq <= chess.H8; sq++ {
		piece := board.Piece(sq)
		if piece.Type() != chess.Pawn {
			continue
		}
		file, rank := int(sq)%8, int(sq)/8
		step, relativeRank := 1, rank
		if piece.Color() == chess.Black {
			step, relativeRank = -1, 7-rank
		}
		blocked := false
		for r := rank + step; r >= 0 && r < 8; r += step {
			for f := max(0, file-1); f <= min(7, file+1); f++ {
				other := board.Piece(chess.Square(r*8 + f))
				if other.Type() == chess.Pawn && (f == file || other.Color() != piece.Color()) {
					blocked = true
				}
			}
		}
		if !blocked {
			sign := -1
			if piece.Color() == perspective {
				sign = 1
			}
			scaled += sign * (passerMiddle[relativeRank]*phase + passerEnding[relativeRank]*(24-phase))
		}
	}
	return scaled / 24
}

func TestPassedPawnScaleAndCorridors(t *testing.T) {
	for _, test := range []struct {
		fen  string
		want int
	}{
		{"7k/8/8/4P3/8/8/8/K7 w - - 0 1", 20},
		{"7k/8/8/4P3/4P3/8/8/K7 w - - 0 1", 20},
		{"7k/8/3p4/4P3/8/8/8/K7 w - - 0 1", 0},
		{"7k/8/8/8/4p3/8/8/K7 b - - 0 1", -20},
		{"7k/4P3/8/8/8/8/8/K7 w - - 0 1", 60},
		{"4n2k/4P3/8/8/8/8/8/K7 w - - 0 1", 58},
		{"7k/8/8/P7/7p/8/8/K7 w - - 0 1", 0},
		{"7k/8/7p/P7/8/8/8/K7 w - - 0 1", 16},
		{"7k/8/8/4P3/8/8/8/KQQQQQQ1 w - - 0 1", 8},
	} {
		p := evalFEN(t, test.fen)
		for _, color := range []chess.Color{chess.White, chess.Black} {
			want := test.want
			if color == chess.Black {
				want = -want
			}
			if got := staticScore(p, color) - referenceBaseStaticScore(p, color); got != want {
				t.Errorf("%s, %s: term %d, want %d", test.fen, color, got, want)
			}
		}
	}
}

func TestPassedPawnOracleAndBoardState(t *testing.T) {
	rng := rand.New(rand.NewPCG(20261208, 41))
	for range 16 {
		p := chess.StartingPosition()
		for range 120 {
			before, key := p.String(), p.RepetitionHash()
			pieces := p.Board().EvaluationPieces()
			for phase := 0; phase <= 24; phase++ {
				original := passedPawnScore(pieces[5], pieces[11], phase)
				mirrored := passedPawnScore(bits.ReverseBytes64(pieces[11]), bits.ReverseBytes64(pieces[5]), phase)
				if mirrored != -original {
					t.Fatalf("%s, phase %d: score %d, mirrored %d", p, phase, original, mirrored)
				}
			}
			for _, color := range []chess.Color{chess.White, chess.Black} {
				if got, want := staticScore(p, color)-referenceBaseStaticScore(p, color), referencePassedPawnScore(p, color); got != want {
					t.Fatalf("%s, %s: term %d, want %d", p, color, got, want)
				}
			}
			if p.String() != before || p.RepetitionHash() != key {
				t.Fatal("evaluation mutated position")
			}
			moves := p.ValidMoves()
			if len(moves) == 0 {
				break
			}
			p = p.Update(&moves[rng.IntN(len(moves))])
		}
	}
}
