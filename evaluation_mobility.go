package main

import (
	"math/bits"

	"github.com/corentings/chess/v2"
)

const (
	mobilityFileA uint64 = 0x8080808080808080
	mobilityFileH uint64 = 0x0101010101010101
)

// Safe means reachable without landing on a friendly piece or on a square
// attacked by an enemy pawn. Pins are left to legal move generation.
func mobilityScore(board *chess.Board, pieces [12]uint64, phase int) int {
	whiteKnights, blackKnights := pieces[4], pieces[10]
	whiteBishops, blackBishops := pieces[3], pieces[9]
	if whiteKnights|blackKnights|whiteBishops|blackBishops == 0 {
		return 0
	}
	whitePawns, blackPawns := pieces[5], pieces[11]
	whiteOccupied := pieces[0] | pieces[1] | pieces[2] | whiteBishops | whiteKnights | whitePawns
	blackOccupied := pieces[6] | pieces[7] | pieces[8] | blackBishops | blackKnights | blackPawns
	whitePawnAttacks := (whitePawns&^mobilityFileA)>>7 | (whitePawns&^mobilityFileH)>>9
	blackPawnAttacks := (blackPawns&^mobilityFileA)<<9 | (blackPawns&^mobilityFileH)<<7
	whiteArea := ^(whiteOccupied | blackPawnAttacks)
	blackArea := ^(blackOccupied | whitePawnAttacks)
	knights := mobilityCount(board, whiteKnights, whiteArea) - mobilityCount(board, blackKnights, blackArea)
	bishops := mobilityCount(board, whiteBishops, whiteArea) - mobilityCount(board, blackBishops, blackArea)
	return knights*(48+phase)/24 + bishops*3
}

func mobilityCount(board *chess.Board, pieces, area uint64) int {
	count := 0
	for pieces != 0 {
		square := chess.Square(63 - bits.TrailingZeros64(pieces))
		pieces &= pieces - 1
		count += bits.OnesCount64(board.AttackMask(square) & area)
	}
	return count
}
