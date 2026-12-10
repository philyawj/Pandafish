//go:build ignore

// Convert optional direct match scores to descriptive relative Elo.
package main

import (
	"encoding/json"
	"log"
	"math"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("pass the completed transfer result files")
	}
	reports := map[string]map[string]float64{}
	for _, path := range os.Args[1:] {
		raw, err := os.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		var result struct {
			Reliable   bool
			Statistics struct {
				Pairs int     `json:"pairs"`
				Score float64 `json:"score"`
				Lower float64 `json:"lower_95"`
				Upper float64 `json:"upper_95"`
			}
		}
		if err := json.Unmarshal(raw, &result); err != nil {
			log.Fatal(err)
		}
		if !result.Reliable || result.Statistics.Pairs != 16 {
			log.Fatalf("incomplete or unreliable transfer sample: %s", path)
		}
		values := map[string]float64{"point": result.Statistics.Score, "lower_95": result.Statistics.Lower, "upper_95": result.Statistics.Upper}
		elo := map[string]float64{}
		for label, score := range values {
			if score > 0 && score < 1 {
				elo[label] = 400 * math.Log10(score/(1-score))
			}
		}
		reports[path] = elo
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(reports); err != nil {
		log.Fatal(err)
	}
}
