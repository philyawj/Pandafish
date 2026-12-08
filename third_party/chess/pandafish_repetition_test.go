package chess

import "testing"

func TestPinnedEnPassantDoesNotPreventRepetition(t *testing.T) {
	for _, tc := range []struct {
		name, fen string
		pinned    bool
	}{
		{"pinned", "4r1k1/8/8/3pP3/8/8/8/4K3 w - d6 0 1", true},
		{"legal", "6k1/8/8/3pP3/8/8/8/4K3 w - d6 0 1", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opt, err := FEN(tc.fen)
			if err != nil {
				t.Fatal(err)
			}
			g := NewGame(opt)
			var ep bool
			for _, m := range g.ValidMoves() {
				ep = ep || m.HasTag(EnPassant)
			}
			if ep == tc.pinned {
				t.Fatalf("unexpected en passant legality: %v", ep)
			}
			for range 2 {
				for _, move := range []string{"e1f1", "g8h8", "f1e1", "h8g8"} {
					if err := g.PushNotationMove(move, UCINotation{}, nil); err != nil {
						t.Fatal(err)
					}
				}
			}
			got := g.Draw(ThreefoldRepetition) == nil
			if got != tc.pinned {
				t.Fatalf("threefold eligibility got %v want %v", got, tc.pinned)
			}
		})
	}
}
