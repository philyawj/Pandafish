package main

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/corentings/chess/v2"
)

// Verify the reused board/base link independently of the fitter's new features.
// Old split names remain data provenance, not an unseen validation claim.
func TestContextCorpusOriginalBase(t *testing.T) {
	dir := "tools/benchmark/research/v0.19-sharp-branches/"
	var roots struct {
		Roots []struct {
			ID, Turn     string
			Alternatives []struct {
				Move        string
				Base, Phase int
				Learnable   bool
			}
		}
	}
	var leaves []struct {
		ID, Move string
		Witness  struct {
			FEN, Reason string
			BaseRoot    int
		}
	}
	for name, target := range map[string]any{"fit-data.json": &roots, "leaves.json": &leaves} {
		b, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(b, target); err != nil {
			t.Fatal(err)
		}
	}
	positions := map[string]struct {
		FEN, Reason string
		BaseRoot    int
	}{}
	for _, row := range leaves {
		positions[row.ID+"/"+row.Move] = row.Witness
	}
	checked := 0
	for _, root := range roots.Roots {
		color := chess.White
		if root.Turn == "b" {
			color = chess.Black
		}
		for _, a := range root.Alternatives {
			if !a.Learnable {
				continue
			}
			w, ok := positions[root.ID+"/"+a.Move]
			if !ok || w.Reason != "static" || w.BaseRoot != a.Base {
				t.Fatal("witness/base link", root.ID, a.Move)
			}
			p := evalFEN(t, w.FEN)
			if got := referencePlacementScore(p, color, originalCorpusPlacement); got != a.Base {
				t.Fatal("original base differs", root.ID, a.Move, got, a.Base)
			}
			checked++
		}
	}
	if checked < 4000 {
		t.Fatal("unexpected corpus coverage", checked)
	}
	t.Log("matched original static witnesses", checked)
}

// The v0.19 labels use the original placement formulas, which remain a
// historical witness oracle even when the playing evaluation changes.
func originalCorpusPlacement(piece chess.PieceType, file, rank, phase int) int {
	center := 6 - (abs(2*file-7)+abs(2*rank-7))/2
	switch piece {
	case chess.Pawn:
		central := max(0, 3-abs(2*file-7))
		return central*min(rank, 3)*4 + max(0, rank-3)*6
	case chess.Knight:
		return center * 8
	case chess.Bishop:
		return center*4 + min(rank, 3)*3
	case chess.Rook:
		if rank == 6 {
			return 20
		}
	case chess.Queen:
		return center * 2
	case chess.King:
		shelter := 0
		if file <= 2 || file >= 5 {
			shelter = 20
		}
		middle := shelter - 12*rank - center*4
		ending := center * 8
		return (middle*phase + ending*(24-phase)) / 24
	}
	return 0
}
