//go:build ignore

// Check Stage 3 cold parity and the preregistered H1 performance criteria.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
)

type row struct {
	ID           string
	Depth, Score int
	Nodes        uint64
	Best         []string
	Complete     bool
}

type metric struct {
	NS, Bytes, Allocs, RSS float64
}

func main() {
	root := flag.String("dir", "", "Stage 3 evidence directory")
	coldOnly := flag.Bool("cold-only", false, "check deterministic cold parity only")
	flag.Parse()
	if *root == "" {
		log.Fatal("-dir is required")
	}
	var inputs struct{ Cases []struct{ ID string } }
	readJSON(filepath.Join(*root, "entry-positions.json"), &inputs)
	if len(inputs.Cases) != 18 {
		log.Fatalf("expected 18 cold roots, found %d", len(inputs.Cases))
	}
	for _, depth := range []int{4, 5} {
		var base, candidate []row
		readJSON(filepath.Join(*root, "h1", fmt.Sprintf("cold-entry-d%d.json", depth)), &base)
		readJSON(filepath.Join(*root, "h1", fmt.Sprintf("cold-h1-d%d.json", depth)), &candidate)
		if len(base) != len(inputs.Cases) || !reflect.DeepEqual(base, candidate) {
			log.Fatalf("cold signatures differ at depth %d", depth)
		}
		for i, result := range base {
			if result.ID != inputs.Cases[i].ID || result.Depth != depth || !result.Complete || result.Nodes == 0 || len(result.Best) != 1 {
				log.Fatalf("invalid cold signature at depth %d: %+v", depth, result)
			}
		}
	}
	if *coldOnly {
		fmt.Println("All 36 cold signatures match at fixed depths four and five.")
		return
	}
	var warm struct {
		Passed bool
		Ratios []float64 `json:"time_ratios"`
	}
	readJSON(filepath.Join(*root, "h1", "warm", "warm-gate.json"), &warm)
	if len(warm.Ratios) != 3 {
		log.Fatal("expected three warm time ratios")
	}
	base := readBenchmarks(*root, "profile", "entry")
	candidate := readBenchmarks(*root, "h1", "cold")
	var ns [3]float64
	for i, m := range base {
		ns[i] = m.NS
	}
	slices.Sort(ns[:])
	spread := (ns[2] - ns[0]) / ns[1]
	slices.Sort(warm.Ratios)
	saving := 1 - warm.Ratios[1]
	bytesRatio := median(base, candidate, func(m metric) float64 { return m.Bytes })
	allocRatio := median(base, candidate, func(m metric) float64 { return m.Allocs })
	peakRSSDelta := peakRSS(candidate) - peakRSS(base)
	passed := warm.Passed && warm.Ratios[1] <= 0.95 && warm.Ratios[2] < 1 &&
		saving >= 1.5*spread && bytesRatio <= 1.01 && allocRatio <= 1.01 && peakRSSDelta <= 2<<20
	must(json.NewEncoder(os.Stdout).Encode(map[string]any{
		"cold_parity_passed": true, "warm_report_passed": warm.Passed, "warm_ratios_sorted": warm.Ratios,
		"warm_median_saving": saving, "entry_relative_timing_range": spread,
		"bytes_ratio": bytesRatio, "allocation_ratio": allocRatio, "peak_rss_delta_bytes": peakRSSDelta,
		"entry_cold": base, "candidate_cold": candidate, "numeric_gate_passed": passed,
	}))
	if !passed {
		os.Exit(1)
	}
}

func readJSON(path string, result any) {
	data, err := os.ReadFile(path)
	must(err)
	must(json.Unmarshal(data, result))
}

func readBenchmarks(root, dir, label string) [3]metric {
	var values [3]metric
	benchmark := regexp.MustCompile(`(?m)^BenchmarkCandidateProfile(?:-1)?\s+360\s+([\d.]+)\s+ns/op\s+(\d+)\s+B/op\s+(\d+)\s+allocs/op`)
	rss := regexp.MustCompile(`(?m)^\s*(\d+)\s+maximum resident set size`)
	for i := range values {
		path := filepath.Join(root, dir, fmt.Sprintf("%s-%d.txt", label, i+1))
		data, err := os.ReadFile(path)
		must(err)
		m, resident := benchmark.FindSubmatch(data), rss.FindSubmatch(data)
		if len(m) != 4 || len(resident) != 2 {
			log.Fatalf("expected one 360-iteration benchmark and peak RSS in %s", path)
		}
		values[i] = metric{number(m[1]), number(m[2]), number(m[3]), number(resident[1])}
	}
	return values
}

func number(text []byte) float64 {
	value, err := strconv.ParseFloat(string(text), 64)
	must(err)
	if value <= 0 {
		log.Fatalf("nonpositive measurement %q", text)
	}
	return value
}

func median(base, candidate [3]metric, field func(metric) float64) float64 {
	a := []float64{field(base[0]), field(base[1]), field(base[2])}
	b := []float64{field(candidate[0]), field(candidate[1]), field(candidate[2])}
	slices.Sort(a)
	slices.Sort(b)
	return b[1] / a[1]
}

func peakRSS(values [3]metric) float64 { return max(values[0].RSS, values[1].RSS, values[2].RSS) }

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
