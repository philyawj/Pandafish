package main

import (
	"math/bits"
	"slices"

	"github.com/corentings/chess/v2"
)

// Quiet-cutoff history is local to one worker and shared by its iterations.
type quietHistory [2][64][64]uint16

func (history *quietHistory) forColor(color chess.Color) *[64][64]uint16 {
	if color == chess.Black {
		return &history[1]
	}
	return &history[0]
}

func (history *quietHistory) remember(color chess.Color, move chess.Move, depth int) {
	if history == nil || !isQuietMove(move) {
		return
	}
	score := &history.forColor(color)[move.S1()][move.S2()]
	bonus := min(128, depth*depth)
	*score += uint16(bonus - bonus*int(*score)/2048)
}

func (history *quietHistory) order(color chess.Color, moves []chess.Move) {
	if history == nil {
		return
	}
	scores := history.forColor(color)
	slices.SortStableFunc(moves, func(a, b chess.Move) int {
		return int(scores[b.S1()][b.S2()]) - int(scores[a.S1()][a.S2()])
	})
}

func reductionMaterial(position *chess.Position) bool {
	pieces := position.Board().EvaluationPieces()
	return bits.OnesCount64(pieces[1]|pieces[2]|pieces[3]|pieces[4]) >= 2 &&
		bits.OnesCount64(pieces[7]|pieces[8]|pieces[9]|pieces[10]) >= 2
}

func ordinaryUncheckedQuiet(move chess.Move) bool {
	return isQuietMove(move) && !move.HasTag(chess.Check) &&
		!move.HasTag(chess.KingSideCastle) && !move.HasTag(chess.QueenSideCastle)
}
