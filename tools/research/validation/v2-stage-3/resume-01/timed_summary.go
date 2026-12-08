//go:build ignore

// Summarize completed depth and nodes from the unchanged timed warm harness.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
	"slices"
)

func main() {
	input := flag.String("input", "", "completed 100 ms warm diagnostic")
	flag.Parse()
	data, err := os.ReadFile(*input)
	if err != nil {
		log.Fatal(err)
	}
	var report struct {
		Mode  string
		Depth int
		Rows  []struct {
			Depth    int
			Nodes    uint64
			SearchMS float64
		}
	}
	if err := json.Unmarshal(data, &report); err != nil {
		log.Fatal(err)
	}
	if report.Mode != "search" || report.Depth != 0 || len(report.Rows) != 1145 {
		log.Fatal("expected 1,145 timed search rows")
	}
	depths := make(map[int]int)
	times := make([]float64, 0, len(report.Rows))
	var nodes uint64
	for _, row := range report.Rows {
		depths[row.Depth]++
		nodes += row.Nodes
		times = append(times, row.SearchMS)
	}
	slices.Sort(times)
	out := json.NewEncoder(os.Stdout)
	out.SetIndent("", "  ")
	if err := out.Encode(map[string]any{
		"roots": len(report.Rows), "completed_depth_counts": depths, "nodes": nodes,
		"median_search_ms": times[len(times)/2], "max_search_ms": times[len(times)-1],
	}); err != nil {
		log.Fatal(err)
	}
}
