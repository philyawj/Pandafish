package main

import (
	"math/rand/v2"
	"testing"

	"github.com/corentings/chess/v2"
)

func referenceMobilityScore(position *chess.Position, perspective chess.Color) int {
	board := position.Board()
	phase, knights, bishops := 0, 0, 0
	for source := chess.A1; source <= chess.H8; source++ {
		piece := board.Piece(source)
		phase += phaseWeight(piece.Type())
		if piece.Type() != chess.Knight && piece.Type() != chess.Bishop {
			continue
		}
		side := piece.Color()
		sign := 1
		if side != perspective {
			sign = -1
		}
		sx, sy := int(source)%8, int(source)/8
		for target := chess.A1; target <= chess.H8; target++ {
			if source == target || board.Piece(target).Color() == side {
				continue
			}
			tx, ty := int(target)%8, int(target)/8
			dx, dy := tx-sx, ty-sy
			if piece.Type() == chess.Knight {
				if abs(dx)*abs(dy) != 2 {
					continue
				}
			} else if abs(dx) != abs(dy) || !openMobilityDiagonal(board, sx, sy, tx, ty) {
				continue
			}
			pawnRank := ty - 1
			if side == chess.White {
				pawnRank = ty + 1
			}
			covered := false
			if pawnRank >= 0 && pawnRank < 8 {
				for _, file := range []int{tx - 1, tx + 1} {
					if file >= 0 && file < 8 {
						pawn := board.Piece(chess.Square(pawnRank*8 + file))
						covered = covered || (pawn.Type() == chess.Pawn && pawn.Color() == side.Other())
					}
				}
			}
			if !covered {
				if piece.Type() == chess.Knight {
					knights += sign
				} else {
					bishops += sign
				}
			}
		}
	}
	phase = min(24, phase)
	return (knights*2*(24-phase)+knights*3*phase)/24 + bishops*3
}

func openMobilityDiagonal(board *chess.Board, x, y, tx, ty int) bool {
	dx, dy := (tx-x)/abs(tx-x), (ty-y)/abs(ty-y)
	for x, y = x+dx, y+dy; x != tx; x, y = x+dx, y+dy {
		if board.Piece(chess.Square(y*8+x)) != chess.NoPiece {
			return false
		}
	}
	return true
}

func TestPawnSafeMobilityBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, fen string
		want      int
	}{
		{"empty diagonals", "6k1/8/8/8/3B4/8/8/K7 w - - 0 1", 36},
		{"friendly wall", "6k1/8/8/8/3B4/2P1P3/8/K7 w - - 0 1", 21},
		{"mirrored wall", "k7/8/2p1p3/3b4/8/8/8/6K1 b - - 0 1", -21},
		{"pawn controls two knight targets", "6k1/3p4/8/8/3N4/8/8/K7 w - - 0 1", 12},
		{"file H has no wrap to file A", "6k1/8/8/8/8/7p/2N5/K7 w - - 0 1", 10},
		{"phase capped with promotions", "6k1/3p4/8/8/3N4/8/8/KQQQQQQ1 w - - 0 1", 18},
		{"no minors", "6k1/3p4/8/8/3P4/8/8/K3R3 w - - 0 1", 0},
		{"pinned bishop still has reach", "k3r3/8/8/8/8/8/4B3/4K3 w - - 0 1", 27},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := evalFEN(t, tc.fen)
			got := staticScore(p, chess.White) - referenceBaseStaticScore(p, chess.White)
			if got != tc.want {
				t.Fatalf("mobility %d, want %d", got, tc.want)
			}
		})
	}
}

func TestPawnSafeMobilityOracleAndBoardState(t *testing.T) {
	rng := rand.New(rand.NewPCG(20261208, 42))
	for range 16 {
		p := chess.StartingPosition()
		for range 120 {
			before, key := p.String(), p.RepetitionHash()
			for _, color := range []chess.Color{chess.White, chess.Black} {
				if got, want := staticScore(p, color)-referenceBaseStaticScore(p, color), referenceMobilityScore(p, color); got != want {
					t.Fatalf("%s, %s: mobility %d, want %d", p, color, got, want)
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
