package chess

import (
	"strings"
	"testing"
)

func TestExpandPGNWithoutMoves(t *testing.T) {
	scanner := NewScanner(strings.NewReader("[Result \"*\"]\n\n*\n"), WithExpandVariations())
	game, err := scanner.ParseNext()
	if err != nil || game == nil || len(game.Moves()) != 0 || game.Outcome() != NoOutcome {
		t.Fatalf("empty game got %v error %v", game, err)
	}
}
