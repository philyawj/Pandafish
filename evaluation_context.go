package main

import (
	"math/bits"

	"github.com/corentings/chess/v2"
)

const evaluationFileA uint64 = 0x8080808080808080
const evaluationFileH uint64 = 0x0101010101010101
const evaluationLightSquares uint64 = 0x55aa55aa55aa55aa

type evaluationMasks struct {
	file, adjacent, forward, passers uint64
	shield, secondShield             uint64
	kingFiles                        uint8
}

var positionMasks = func() [2][64]evaluationMasks {
	var masks [2][64]evaluationMasks
	for side := range masks {
		step := 1 - 2*side
		for square := range masks[side] {
			file, rank := square%8, square/8
			fileMask := evaluationFileA >> file
			m := &masks[side][square]
			m.file = fileMask
			for dx := -1; dx <= 1; dx++ {
				nearFile := file + dx
				if nearFile < 0 || nearFile >= 8 {
					continue
				}
				nearMask := evaluationFileA >> nearFile
				if dx != 0 {
					m.adjacent |= nearMask
				}
				for r := rank + step; r >= 0 && r < 8; r += step {
					bit := uint64(1) << (63 - 8*r - nearFile)
					m.passers |= bit
					if dx == 0 {
						m.forward |= bit
					}
					if r == rank+step {
						m.shield |= bit
					}
					if r == rank+2*step {
						m.secondShield |= bit
					}
				}
				m.kingFiles |= uint8(128 >> nearFile)
			}
		}
	}
	return masks
}()

func evaluationPawnAttacks(pawns uint64, side int) uint64 {
	if side == 0 {
		return ((pawns &^ evaluationFileA) >> 7) | ((pawns &^ evaluationFileH) >> 9)
	}
	return ((pawns &^ evaluationFileA) << 9) | ((pawns &^ evaluationFileH) << 7)
}

func positionalEvaluation(board *chess.Board, pieces [12]uint64, phase int) (int, int) {
	white := pieces[0] | pieces[1] | pieces[2] | pieces[3] | pieces[4] | pieces[5]
	black := pieces[6] | pieces[7] | pieces[8] | pieces[9] | pieces[10] | pieces[11]
	placement := &basePieceScores[phase]
	whiteBase, whiteMG, whiteEG := positionalTerms(board, &pieces, placement, 0, white, black)
	blackBase, blackMG, blackEG := positionalTerms(board, &pieces, placement, 1, black, white)
	context := ((whiteMG-blackMG)*phase + (whiteEG-blackEG)*(24-phase)) / 24
	return whiteBase + blackBase, context
}

func pawnOccupiedFiles(pawns uint64) uint8 {
	pawns |= pawns >> 32
	pawns |= pawns >> 16
	pawns |= pawns >> 8
	return uint8(pawns)
}

func positionalTerms(board *chess.Board, pieces *[12]uint64, placement *[12][64]int16, side int, ours, theirs uint64) (base, mg, eg int) {
	offset, enemy := 6*side, 6*(1-side)
	pawns, enemyPawns := pieces[offset+5], pieces[enemy+5]
	pawnControl := evaluationPawnAttacks(pawns, side)
	enemyControl := evaluationPawnAttacks(enemyPawns, 1-side)
	bishops := pieces[offset+3]
	if bishops&evaluationLightSquares != 0 && bishops & ^evaluationLightSquares != 0 {
		mg, eg = 24, 34
	}

	occupied := ours | theirs
	for remaining := pawns; remaining != 0; {
		sq := bits.LeadingZeros64(remaining)
		bit := uint64(1) << (63 - sq)
		remaining &^= bit
		base += int(placement[offset+5][sq])
		m := positionMasks[side][sq]
		rank := sq / 8
		next := bit >> 8
		if side != 0 {
			rank = 7 - rank
			next = bit << 8
		}
		if m.adjacent&pawns == 0 {
			mg -= 10
			eg -= 12
		}
		if bit&pawnControl != 0 {
			mg += 6
			eg += 3 + rank
		}
		if m.forward&pawns != 0 {
			mg -= 10
			eg -= 16
		} else if m.passers&enemyPawns == 0 {
			bonus := [8]int{0, 0, 5, 11, 23, 43, 72, 0}[rank]
			if occupied&next != 0 {
				bonus /= 2
			}
			mg += bonus / 3
			eg += bonus
		}
	}

	var enemyRing uint64
	enemyKing := bits.LeadingZeros64(pieces[enemy])
	if enemyKing < 64 && pieces[offset+1]|pieces[offset+2] != 0 {
		enemyRing = exchangeGeometry.kings[enemyKing]
	}
	available := ^(ours | enemyControl)
	attackers, pressure := 0, 0
	for i, kind := range [4]chess.PieceType{chess.Queen, chess.Rook, chess.Bishop, chess.Knight} {
		for remaining := pieces[offset+i+1]; remaining != 0; {
			sq := bits.LeadingZeros64(remaining)
			remaining &^= uint64(1) << (63 - sq)
			base += int(placement[offset+i+1][sq])
			attacks := board.EvaluationAttacks(chess.Square(sq), kind)
			mobility := bits.OnesCount64(attacks&available) - [4]int{8, 6, 5, 4}[i]
			mg += mobility * [4]int{1, 2, 4, 4}[i]
			eg += mobility * [4]int{1, 3, 3, 3}[i]
			if hits := attacks & enemyRing &^ ours; hits != 0 {
				attackers++
				pressure += bits.OnesCount64(hits) * [4]int{3, 2, 2, 2}[i]
			}
			if kind == chess.Rook {
				file := positionMasks[side][sq].file
				if file&pawns == 0 {
					mg += 12
					eg += 6
					if file&enemyPawns == 0 {
						mg += 9
						eg += 4
					}
				}
			}
		}
	}
	if attackers >= 2 {
		mg += min(96, pressure*min(attackers, 4))
	}
	kings := pieces[offset]
	king := bits.LeadingZeros64(kings)
	for kings != 0 {
		sq := bits.LeadingZeros64(kings)
		kings &^= uint64(1) << (63 - sq)
		base += int(placement[offset][sq])
	}
	if king < 64 && pieces[enemy+1]|pieces[enemy+2] != 0 {
		m := positionMasks[side][king]
		mg += 11*bits.OnesCount64(pawns&m.shield) + 5*bits.OnesCount64(pawns&m.secondShield)
		exposed := m.kingFiles &^ pawnOccupiedFiles(pawns)
		mg -= 7*bits.OnesCount8(exposed) + 6*bits.OnesCount8(exposed&^pawnOccupiedFiles(enemyPawns))
	}
	return base, mg, eg
}
