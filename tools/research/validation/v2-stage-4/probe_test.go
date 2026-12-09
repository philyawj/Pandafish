//go:build stage4probe

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/corentings/chess/v2"
)

func stage4Cohort(t testing.TB) []*chess.Position {
	t.Helper()
	raw, err := os.ReadFile(os.Getenv("STAGE4_COHORT"))
	if err != nil {
		t.Fatal(err)
	}
	var cohort struct {
		Rows []struct{ FEN string }
	}
	if err := json.Unmarshal(raw, &cohort); err != nil || len(cohort.Rows) != 1145 {
		t.Fatalf("historical cohort: %d rows, %v", len(cohort.Rows), err)
	}
	positions := make([]*chess.Position, len(cohort.Rows))
	for i, row := range cohort.Rows {
		option, err := chess.FEN(row.FEN)
		if err != nil {
			t.Fatal(err)
		}
		positions[i] = chess.NewGame(option).Position()
	}
	return positions
}

func TestStage4Activation(t *testing.T) {
	type phaseBin struct {
		Roots, Active, AbsSum, AbsMax int
	}
	positions := stage4Cohort(t)
	var result [3]phaseBin
	for _, p := range positions {
		phase := 0
		for square := chess.A1; square <= chess.H8; square++ {
			phase += phaseWeight(p.Board().Piece(square).Type())
		}
		delta := abs(staticScore(p, chess.White) - referenceBaseStaticScore(p, chess.White))
		bin := &result[min(23, phase)/8]
		bin.Roots++
		if delta != 0 {
			bin.Active++
			bin.AbsSum += delta
			bin.AbsMax = max(bin.AbsMax, delta)
		}
	}
	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("phase bins 0–7, 8–15, 16–24: %s\n", raw)
}

var stage4EvalSink int

func BenchmarkStage4Static(b *testing.B) {
	positions := stage4Cohort(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stage4EvalSink = staticScore(positions[i%len(positions)], chess.White)
	}
}
