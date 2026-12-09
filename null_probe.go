package main

import (
	"math/bits"

	"github.com/corentings/chess/v2"
)

func (worker *searcher) canProbeNull(position *chess.Position, depth, alpha, beta int, checked bool) bool {
	if !worker.nullEnabled || worker.nullBlocked || depth < 4 || checked ||
		beta != alpha+1 || abs(beta) >= mateBound-1 || position.HalfMoveClock() >= 80 ||
		worker.repetitions[position.RepetitionHash()] != 1 || position.LegalEnPassantSquare() != chess.NoSquare {
		return false
	}
	pieces := position.Board().EvaluationPieces()
	side := 0
	if position.Turn() == chess.Black {
		side = 6
	}
	return pieces[side+5] != 0 &&
		bits.OnesCount64(pieces[side+1]|pieces[side+2]|pieces[side+3]|pieces[side+4]) >= 2 &&
		staticScore(position, position.Turn()) >= beta+48
}

// The passed position and its descendants use private repetition state.
// The real board, table and history are restored before legal continuations.
func (worker *searcher) nullCutoff(position *chess.Position, depth, alpha, beta, ply int) (cutoff, complete bool) {
	worker.nullBlocked = true
	history, killers := worker.history, worker.killers
	worker.history, worker.killers = nil, nil
	defer func() {
		worker.history, worker.killers = history, killers
		worker.nullBlocked = false
	}()

	table, repetitions, key := worker.table, worker.repetitions, worker.historyKey
	worker.table, worker.repetitions, worker.historyKey = nil, worker.nullRepetitions, 0
	passed := worker.nullPosition.Update(position, nil)
	score, complete := worker.searchAtPly(passed, depth-3, -beta, 1-beta, false, ply+1)
	worker.nullRepetitions = worker.repetitions
	worker.table, worker.repetitions, worker.historyKey = table, repetitions, key
	if !complete || -score < beta || abs(score) >= mateBound {
		return false, complete
	}
	if depth < 6 {
		return true, true
	}

	// The caller already pushed the real position. Verification must use
	// that same occurrence count and retain its actual terminal precedence.
	worker.nodes++
	score, complete = worker.searchEntered(position, depth-2, alpha, beta, false, ply)
	return complete && score >= beta && abs(score) < mateBound, complete
}
