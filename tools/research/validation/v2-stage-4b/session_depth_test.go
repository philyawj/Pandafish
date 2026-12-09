//go:build stage4bsession

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// Compare actual UCI session search at matched depths, with legal moves
// checked against the same supplied histories. Keep each completed query.
func TestStage4BSessionDepth(t *testing.T) {
	var input struct {
		Cases []probeCase
	}
	if err := load(os.Getenv("STAGE4B_DEPTH_INPUT"), &input); err != nil {
		t.Fatal(err)
	}
	out, err := os.OpenFile(os.Getenv("STAGE4B_DEPTH_OUTPUT"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	encode := json.NewEncoder(out)
	for _, actor := range []string{"BASELINE", "CANDIDATE"} {
		path := os.Getenv("STAGE4B_DEPTH_" + actor)
		e, err := startEngine(path, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { e.close() })
		for _, c := range input.Cases {
			switch {
			case c.Position == "":
				c.Position = "position fen " + c.FEN
			case !strings.HasPrefix(c.Position, "position "):
				c.Position = "position " + c.Position
			}
			game, err := probeGame(c)
			if err != nil {
				t.Fatal(err)
			}
			for _, depth := range []int{6, 7} {
				if err := e.send("ucinewgame"); err != nil {
					t.Fatal(err)
				}
				if err := e.send("isready"); err != nil {
					t.Fatal(err)
				}
				if _, err := e.wait("readyok", 5*time.Second); err != nil {
					t.Fatal(err)
				}
				q := e.probe(c.Position, fmt.Sprintf("go depth %d", depth), 45*time.Second)
				row := struct {
					ID, Actor string
					Depth     int
					Query     probeQuery
				}{c.ID, actor, depth, q}
				if err := encode.Encode(row); err != nil {
					t.Fatal(err)
				}
				if q.Error != "" || !validProbeMove(game, q.Move) || q.Move != "0000" && q.Score.Depth != depth {
					t.Fatalf("incomplete query %s depth %d: %v", c.ID, depth, q)
				}
			}
		}
	}
}
