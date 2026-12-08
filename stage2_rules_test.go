package main

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/corentings/chess/v2"
	"github.com/philyawj/Pandafish/internal/rulesoracle"
)

func TestStockfishRulesOracle(t *testing.T) {
	path := os.Getenv("PANDAFISH_STOCKFISH")
	if path == "" {
		t.Skip("set PANDAFISH_STOCKFISH to the pinned independent executable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	o, err := rulesoracle.Open(ctx, path, os.Getenv("PANDAFISH_STOCKFISH_SHA256"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := o.Close(); err != nil {
			t.Error(err)
		}
	})
	for _, tc := range []struct {
		name, position string
		depth          int
		nodes          uint64
	}{
		{"start", "startpos", 4, 197281},
		{"castling", "fen r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", 3, 97862},
		{"checks", "fen 8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1", 3, 2812},
		{"promotion", "fen r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1", 3, 9467},
		{"pinned en passant", "fen 4r1k1/8/8/3pP3/8/8/8/4K3 w - d6 0 1", 1, 6},
		{"mate", "fen 7k/6Q1/6K1/8/8/8/8/8 b - - 150 75", 1, 0},
		{"stalemate", "fen 7k/5Q2/6K1/8/8/8/8/8 b - - 0 1", 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			external, err := o.Inspect("position "+tc.position, tc.depth)
			if err != nil {
				t.Fatal(err)
			}
			if external.Nodes != tc.nodes {
				t.Fatalf("Stockfish perft got %d want %d", external.Nodes, tc.nodes)
			}
			game, err := parsePosition(strings.Fields(tc.position))
			if err != nil {
				t.Fatal(err)
			}
			p := game.Position()
			fields := strings.Fields(p.String())
			fields[3] = "-"
			if sq := p.LegalEnPassantSquare(); sq != chess.NoSquare {
				fields[3] = sq.String()
			}
			if !slices.Equal(fields, strings.Fields(external.FEN)) {
				t.Fatalf("position mismatch: %q vs %q", fields, external.FEN)
			}
			moves := p.AppendSearchMoves(nil, false)
			if len(moves) != len(external.Moves) {
				t.Fatalf("legal-move count %d vs %d", len(moves), len(external.Moves))
			}
			for _, m := range moves {
				want, ok := external.Moves[m.String()]
				child := p.UpdateSearch(&m)
				got := localPerft(child, tc.depth-1)
				if !ok || got != want {
					t.Errorf("%s perft %d vs %d", m.String(), got, want)
				}
				reparsed, err := parsePosition(append([]string{"fen"}, strings.Fields(child.String())...))
				if err != nil || reparsed.Position().ZobristHash() != child.ZobristHash() ||
					reparsed.Position().RepetitionHash() != child.RepetitionHash() {
					t.Errorf("rebuild child hash for %s: %v", m.String(), err)
				}
			}
			if len(moves) == 0 && ((p.SearchStatus() == chess.Checkmate) != external.Checked) {
				t.Errorf("terminal status %v vs checkers present %v", p.SearchStatus(), external.Checked)
			}
		})
	}
}

func localPerft(p *chess.Position, depth int) uint64 {
	if depth == 0 {
		return 1
	}
	var count uint64
	for _, m := range p.AppendSearchMoves(nil, false) {
		count += localPerft(p.UpdateSearch(&m), depth-1)
	}
	return count
}
