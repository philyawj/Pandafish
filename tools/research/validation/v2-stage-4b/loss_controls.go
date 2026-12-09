//go:build ignore

// Select the first normal candidate loss of each color in each completed
// development shard. Inspect the candidate's decisions near one third and
// two thirds of the actual game, with the full played position history.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/corentings/chess/v2"
)

type gameResult struct {
	Start struct {
		ID             int
		CandidateWhite bool `json:"candidate_white"`
	}
	Game struct {
		Result, Ending, PGN string
	}
}

type probe struct {
	ID       string `json:"id"`
	FEN      string `json:"fen"`
	Position string `json:"position"`
	Played   string `json:"played"`
	Source   string `json:"source"`
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("specify completed development shard directories")
	}
	var cases []probe
	for _, dir := range os.Args[1:] {
		paths, err := filepath.Glob(filepath.Join(dir, "result-*.json"))
		if err != nil {
			log.Fatal(err)
		}
		seen := map[bool]bool{}
		for _, path := range paths {
			var r gameResult
			b, err := os.ReadFile(path)
			if err != nil {
				log.Fatal(err)
			}
			if err := json.Unmarshal(b, &r); err != nil {
				log.Fatal(err)
			}
			white := r.Start.CandidateWhite
			if seen[white] || r.Game.Ending != "Checkmate" ||
				(white && r.Game.Result != "0-1") || (!white && r.Game.Result != "1-0") {
				continue
			}
			decode, err := chess.PGN(strings.NewReader(r.Game.PGN))
			if err != nil {
				log.Fatalf("%s: %v", path, err)
			}
			game := chess.NewGame(decode)
			moves, positions := game.Moves(), game.Positions()
			for _, ply := range []int{len(moves) / 3, len(moves) * 2 / 3} {
				if (positions[ply].Turn() == chess.White) != white {
					ply++
				}
				if ply >= len(moves) {
					continue
				}
				history := make([]string, ply)
				for i, move := range moves[:ply] {
					history[i] = move.String()
				}
				cases = append(cases, probe{
					ID:       fmt.Sprintf("%s-attempt%d-ply%d", filepath.Base(dir), r.Start.ID, ply),
					FEN:      positions[ply].String(),
					Position: "position startpos moves " + strings.Join(history, " "),
					Played:   moves[ply].String(),
					Source:   path,
				})
			}
			seen[white] = true
			if len(seen) == 2 {
				break
			}
		}
		if len(seen) != 2 {
			log.Fatalf("%s has no normal candidate loss for both colors", dir)
		}
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string][]probe{"cases": cases}); err != nil {
		log.Fatal(err)
	}
}
