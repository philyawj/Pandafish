package main

import "github.com/corentings/chess/v2"

// Only reversible history can recur. Capture immutable hashes before starting
// the worker, so protocol updates cannot race with history collection.
func repetitionHistory(game *chess.Game) []uint64 {
	positions := game.Positions()
	end := len(positions) - 1
	history := make([]uint64, 0, min(end, game.Position().HalfMoveClock()))
	for _, p := range positions[max(0, end-game.Position().HalfMoveClock()):end] {
		history = append(history, p.RepetitionHash())
	}
	return history
}

// A count-set fingerprint distinguishes draw-sensitive cache contexts. Order
// does not affect threefold eligibility. Like the board hash it is probabilistic.
func repetitionToken(key uint64, count int) uint64 {
	if count == 0 {
		return 0
	}
	x := key + uint64(count)*0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// pushKey adds a position and returns its count before the push.
func (w *searcher) pushKey(key uint64) int {
	if w.repetitions == nil {
		w.repetitions = make(map[uint64]int)
	}
	n := w.repetitions[key]
	w.historyKey ^= repetitionToken(key, n) ^ repetitionToken(key, n+1)
	w.repetitions[key] = n + 1
	return n
}

type repetitionFrame struct {
	key, historyKey uint64
	count           int
}

func (w *searcher) pushPosition(p *chess.Position) repetitionFrame {
	key, historyKey := p.RepetitionHash(), w.historyKey
	return repetitionFrame{key: key, historyKey: historyKey, count: w.pushKey(key)}
}

// Descendants unwind before their parent, including irreversible child
// searches that temporarily reset the table's history fingerprint.
func (w *searcher) popPosition(frame repetitionFrame) {
	w.historyKey = frame.historyKey
	if frame.count == 0 {
		delete(w.repetitions, frame.key)
	} else {
		w.repetitions[frame.key] = frame.count
	}
}
