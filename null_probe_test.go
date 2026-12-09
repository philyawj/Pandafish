package main

import (
	"testing"

	"github.com/corentings/chess/v2"
)

func TestNullProbeEligibilityAndStateRestoration(t *testing.T) {
	position := chess.StartingPosition()
	table := newTable()
	worker := searcher{nullEnabled: true, table: table, history: new(quietHistory), killers: new(killerTable)}
	worker.pushPosition(position)
	key, hash := worker.historyKey, position.RepetitionHash()
	if !worker.canProbeNull(position, 4, -251, -250, false) {
		t.Fatal("uncontested starting-position null scout did not activate")
	}
	if cutoff, complete := worker.nullCutoff(position, 4, -251, -250, 0); !complete || !cutoff {
		t.Fatalf("null scout completed=%t cutoff=%t", complete, cutoff)
	}
	if worker.table != table || worker.history == nil || worker.killers == nil ||
		worker.nullBlocked || worker.historyKey != key || worker.repetitions[hash] != 1 ||
		len(worker.nullRepetitions) != 0 || position.RepetitionHash() != hash {
		t.Fatal("null scout changed real search state")
	}
	worker.pushPosition(position)
	if worker.canProbeNull(position, 4, -251, -250, false) {
		t.Fatal("null scout activated on repeated history")
	}
	for _, fen := range []string{
		"8/8/8/8/8/4k3/4p3/4K3 b - - 0 1",
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 80 41",
		"r3k2r/8/8/3pP3/8/8/8/R3K2R w KQkq d6 0 1",
	} {
		p := evalFEN(t, fen)
		worker.pushPosition(p)
		if worker.canProbeNull(p, 4, -251, -250, false) {
			t.Errorf("unsafe null scout on %s", fen)
		}
		worker.popPosition(p)
	}
}
