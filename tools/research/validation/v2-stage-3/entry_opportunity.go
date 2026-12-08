//go:build ignore

// Materialize an out-of-tree Go overlay for an unchanged-search opportunity study.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	source := flag.String("source", "", "frozen Stage 2 source directory")
	out := flag.String("out", "", "new overlay directory")
	flag.Parse()
	if *source == "" || *out == "" {
		log.Fatal("both -source and -out are required")
	}
	root, err := filepath.Abs(*source)
	check(err)
	dir, err := filepath.Abs(*out)
	check(err)
	path := filepath.Join(root, "search.go")
	baseline, err := os.ReadFile(path)
	check(err)
	code := replaceOnce(string(baseline), "type searcher struct {", "type searcher struct {\n\topportunity *stage3Opportunity")
	code = replaceOnce(code, `if moveIndex == 0 {`, `
		var scoutStart uint64
		var outerScout, eligibleScout bool
		if study := worker.opportunity; study != nil && moveIndex > 0 {
			study.scouts++
			if picker.stage == 3 && !checked && !move.HasTag(chess.Check) {
				study.suffixScouts++
				if study.learned[position.Turn()][encodeMove(move)] {
					study.learnedScouts++
				}
				if depth >= 3 && moveIndex >= 5 && beta == alpha+1 && abs(alpha) < mateBound-1 &&
					!move.HasTag(chess.KingSideCastle) && !move.HasTag(chess.QueenSideCastle) {
					eligibleScout = true
					outerScout = study.scoutNesting == 0
					study.scoutNesting++
					study.guardedScouts++
					scoutStart = worker.nodes
				}
			}
		}
		if moveIndex == 0 {`)
	scout := `score, complete = worker.childSearch(child, depth-1, -alpha-1, -alpha, move.HasTag(chess.Check), ply+1)`
	code = replaceOnce(code, scout, scout+`
			if eligibleScout {
				study := worker.opportunity
				study.scoutNesting--
				if outerScout {
					study.guardedScoutNodes += worker.nodes - scoutStart
				}
				if complete && (-score > alpha || abs(score) >= mateBound) {
					study.fullDepthRechecks++
				}
			}`)
	code = replaceOnce(code, `worker.killers.remember(ply, move)`, `
			if study := worker.opportunity; study != nil {
				study.cutoffs++
				if moveIndex > 0 && picker.stage == 3 && !checked && !move.HasTag(chess.Check) {
					study.suffixCutoffs++
					signature := encodeMove(move)
					if study.learned[position.Turn()][signature] {
						study.repeatSuffixCutoffs++
					}
					study.learned[position.Turn()][signature] = true
				}
			}
			worker.killers.remember(ply, move)`)
	check(os.Mkdir(dir, 0755))
	implementation := filepath.Join(dir, "search.go")
	test := filepath.Join(dir, "stage3_opportunity_test.go")
	check(os.WriteFile(implementation, []byte(code), 0644))
	check(os.WriteFile(test, []byte(fixture), 0644))
	overlay, err := json.MarshalIndent(map[string]any{"Replace": map[string]string{
		path: implementation, filepath.Join(root, filepath.Base(test)): test,
	}}, "", "  ")
	check(err)
	check(os.WriteFile(filepath.Join(dir, "overlay.json"), overlay, 0644))
}

func replaceOnce(source, old, replacement string) string {
	if strings.Count(source, old) != 1 {
		log.Fatalf("unexpected entry source at %q", old)
	}
	return strings.Replace(source, old, replacement, 1)
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

const fixture = `package main

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/corentings/chess/v2"
)

type stage3Opportunity struct {
	scouts, suffixScouts, learnedScouts uint64
	cutoffs, suffixCutoffs, repeatSuffixCutoffs uint64
	guardedScouts, guardedScoutNodes, fullDepthRechecks uint64
	scoutNesting int
	learned [3][4097]bool
}

func TestStage3EntryOpportunity(t *testing.T) {
	out := os.Getenv("PANDAFISH_OPPORTUNITY")
	if out == "" {
		t.Skip("explicit opportunity output required")
	}
	type observation struct {
		Roots, Nodes, Scouts, SuffixScouts, PreviouslySuccessfulSuffixScouts uint64
		Cutoffs, SuffixCutoffs, RepeatSuffixCutoffs uint64
		GuardedScouts, OuterGuardedScoutNodes, FullDepthAlphaOrMateRechecks uint64
	}
	stats := map[string]*observation{"White": {}, "Black": {}}
	previous := researchSearchOverride
	defer func() { researchSearchOverride = previous }()
	researchSearchOverride = func(ctx context.Context, p *chess.Position, limits goLimits, budget timeBudget, start time.Time, table *transpositionTable, history []uint64) searchResult {
		table.generation++
		study := stage3Opportunity{}
		worker := searcher{ctx: ctx, table: table, killers: new(killerTable), opportunity: &study}
		for _, key := range history {
			worker.pushKey(key)
		}
		result := worker.iterate(p, rootMoves(p, limits.searchMoves), limits.depth, budget, start)
		if study.scoutNesting != 0 {
			t.Fatal("unclosed scout scope")
		}
		turn := "White"
		if p.Turn() == chess.Black {
			turn = "Black"
		}
		r := stats[turn]
		r.Roots++
		r.Nodes += result.metrics.Nodes
		r.Scouts += study.scouts
		r.SuffixScouts += study.suffixScouts
		r.PreviouslySuccessfulSuffixScouts += study.learnedScouts
		r.Cutoffs += study.cutoffs
		r.SuffixCutoffs += study.suffixCutoffs
		r.RepeatSuffixCutoffs += study.repeatSuffixCutoffs
		r.GuardedScouts += study.guardedScouts
		r.OuterGuardedScoutNodes += study.guardedScoutNodes
		r.FullDepthAlphaOrMateRechecks += study.fullDepthRechecks
		return result
	}
	TestResearchWarmWorkload(t)
	data, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, append(data, '\n'), 0644); err != nil {
		t.Fatal(err)
	}
}
`
