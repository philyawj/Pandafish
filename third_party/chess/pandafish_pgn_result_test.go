package chess

import (
	"strings"
	"testing"
)

func TestPGNMovetextResult(t *testing.T) {
	for _, result := range []Outcome{WhiteWon, BlackWon, Draw, NoOutcome} {
		t.Run(result.String(), func(t *testing.T) {
			option, err := PGN(strings.NewReader("[Termination \"fixture\"]\n\n1. e4 e5 " + result.String()))
			if err != nil {
				t.Fatal(err)
			}
			game := NewGame(option)
			if game.Outcome() != result || len(game.Moves()) != 2 {
				t.Fatalf("got %q and %d moves, want %q and 2 moves", game.Outcome(), len(game.Moves()), result)
			}
		})
	}
}
