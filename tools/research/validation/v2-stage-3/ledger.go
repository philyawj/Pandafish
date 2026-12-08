//go:build ignore

// Sum Stage 3 outer time receipts and explicit fixture-start allowances.
package main

import (
	"encoding/json"
	"flag"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type usage struct {
	Receipts           int     `json:"receipts"`
	CPUSeconds         float64 `json:"cpu_seconds"`
	ProfileWallSeconds float64 `json:"benchmark_host_wall_seconds"`
}

func main() {
	root := flag.String("dir", "", "Stage 3 evidence directory")
	fixtureStarts := flag.Int("fixture-starts", 0, "conservative stage fixture debit")
	flag.Parse()
	if *root == "" || *fixtureStarts < 0 {
		log.Fatal("an evidence directory and nonnegative fixture count are required")
	}
	timer := regexp.MustCompile(`(?m)^real ([\d.]+)\s*\nuser ([\d.]+)\s*\nsys ([\d.]+)$`)
	var total usage
	err := filepath.WalkDir(*root, func(path string, item fs.DirEntry, err error) error {
		if err != nil || item.IsDir() || filepath.Ext(path) != ".txt" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(*root, path)
		if err != nil {
			return err
		}
		for _, match := range timer.FindAllSubmatch(data, -1) {
			total.Receipts++
			total.CPUSeconds += number(match[2]) + number(match[3])
			if strings.HasPrefix(rel, "profile/") || strings.HasPrefix(rel, "opportunity/") ||
				rel == "h1/functional-warm.txt" || strings.HasPrefix(rel, "h1/cold-") && rel != "h1/cold-parity.txt" ||
				rel == "h1/warm.time.txt" {
				total.ProfileWallSeconds += number(match[1])
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	output := json.NewEncoder(os.Stdout)
	output.SetIndent("", "  ")
	if err := output.Encode(struct {
		usage
		CPUHours, HostHours float64
		FixtureStarts       int
	}{total, total.CPUSeconds / 3600, total.ProfileWallSeconds / 3600, *fixtureStarts}); err != nil {
		log.Fatal(err)
	}
}

func number(raw []byte) float64 {
	value, err := strconv.ParseFloat(string(raw), 64)
	if err != nil {
		log.Fatal(err)
	}
	return value
}
