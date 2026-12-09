package main

import (
	"math/bits"

	"github.com/corentings/chess/v2"
)

// All evaluation/search scores are centipawns. Mate exceeds any legal material
// balance plus positional terms, including positions with promoted pieces.
const mateScore = 1000000

var pieceValues = map[chess.PieceType]int{
	chess.Pawn: 100, chess.Knight: 300, chess.Bishop: 300, chess.Rook: 500, chess.Queen: 900,
}

func evaluate(position *chess.Position, perspective chess.Color) int {
	switch position.Status() {
	case chess.Checkmate:
		if position.Turn() == perspective {
			return -mateScore
		}
		return mateScore
	case chess.Stalemate:
		return 0
	}
	return staticScore(position, perspective)
}

// Original, small placement formulas rather than copied/tuned engine tables.
// Relative rank is zero on each side's home rank. The king's middlegame and
// endgame preferences blend using remaining non-pawn material (24 at start).
func placement(piece chess.PieceType, file, rank, phase int) int {
	center := 6 - (abs(2*file-7)+abs(2*rank-7))/2 // -1 on corners; 5 on central squares.
	var middle, ending int
	switch piece {
	case chess.Pawn:
		// Center pawns get space; flank pawns are not rewarded for rushing forward.
		central := max(0, 3-abs(2*file-7))
		middle = central*min(rank, 3)*4 + max(0, rank-3)*4
		ending = 20 + central*min(rank, 3)*2 + max(0, rank-2)*7
	case chess.Knight:
		middle, ending = 20+center*6, 6+center*5
	case chess.Bishop:
		middle, ending = 32+center*2+min(rank, 3)*3, 34+center*3
	case chess.Rook:
		middle, ending = 5, 35
		if rank == 6 {
			middle, ending = middle+18, ending+12
		}
	case chess.Queen:
		middle, ending = 50+center, 70+center*3
	case chess.King:
		// Prefer the home rank and shelter-side files while material remains.
		shelter := 0
		if file <= 2 || file >= 5 {
			shelter = 20
		}
		middle = shelter - 11*rank - center*4
		ending = center * 9
	}
	return (middle*phase + ending*(24-phase)) / 24
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
func phaseWeight(piece chess.PieceType) int {
	switch piece {
	case chess.Knight, chess.Bishop:
		return 1
	case chess.Rook:
		return 2
	case chess.Queen:
		return 4
	}
	return 0
}
func staticScore(position *chess.Position, perspective chess.Color) int {
	pieces := position.Board().EvaluationPieces()
	phase := evaluationPhase(pieces)
	score := baseEvaluation(pieces, phase) + contextualEvaluation(position.Board(), pieces, phase)
	if perspective == chess.Black {
		return -score
	}
	return score
}

func evaluationPhase(pieces [12]uint64) int {
	phase := 0
	for index, mask := range pieces {
		phase += bits.OnesCount64(mask) * phaseWeight(evaluationPieceTypes[index])
	}
	return min(24, phase)
}

func baseEvaluation(pieces [12]uint64, phase int) int {
	score := 0
	for index, mask := range pieces {
		for mask != 0 {
			sq := bits.LeadingZeros64(mask)
			mask &^= uint64(1) << uint(63-sq)
			score += int(basePieceScores[phase][index][sq])
		}
	}
	return score
}

// Retained separately for material invariants and diagnostics.
func materialScore(position *chess.Position, perspective chess.Color) int {
	score := 0
	for square := chess.A1; square <= chess.H8; square++ {
		piece := position.Board().Piece(square)
		value := pieceValues[piece.Type()]
		if piece.Color() == perspective {
			score += value
		} else {
			score -= value
		}
	}
	return score
}
