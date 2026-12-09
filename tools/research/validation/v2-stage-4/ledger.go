//go:build ignore

// Sum Stage 4 outer timers, durable competitive launches, and replay attempts.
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

func main() {
	root := flag.String("dir", "", "Stage 4 evidence directory")
	fixtures := flag.Int("fixtures", 0, "conservative fixture starts")
	cpuAllowance := flag.Float64("cpu-allowance", 0, "CPU seconds for untimed setup and processing")
	hostAllowance := flag.Float64("host-allowance", 0, "host seconds for untimed benchmark setup and processing")
	flag.Parse()
	if *root == "" || *fixtures < 0 || *cpuAllowance < 0 || *hostAllowance < 0 {
		log.Fatal("specify an evidence directory and nonnegative allowances")
	}
	var total struct {
		Receipts, CompetitiveStarts, ReplayStarts, FixtureStarts, ChargedStarts    int
		MeasuredCPUSeconds, MeasuredHostSeconds, ChargedCPUHours, ChargedHostHours float64
	}
	total.FixtureStarts = *fixtures
	timer := regexp.MustCompile(`(?m)^real ([\d.]+)\s*\nuser ([\d.]+)\s*\nsys ([\d.]+)$`)
	err := filepath.WalkDir(*root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		name := entry.Name()
		switch {
		case strings.HasPrefix(name, "start-") && filepath.Ext(path) == ".json":
			total.CompetitiveStarts++
		case strings.HasPrefix(name, "replay-") && filepath.Ext(path) == ".json":
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			var result struct{ Attempts map[string]string }
			if err := json.Unmarshal(data, &result); err != nil {
				return err
			}
			total.ReplayStarts += len(result.Attempts)
		case filepath.Ext(path) == ".txt":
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
				total.MeasuredCPUSeconds += number(match[2]) + number(match[3])
				if strings.Contains(rel, "-performance/") ||
					strings.Contains(name, "-match.txt") || strings.Contains(name, "-replay-time.txt") {
					total.MeasuredHostSeconds += number(match[1])
				}
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	total.ChargedStarts = total.CompetitiveStarts + total.ReplayStarts + total.FixtureStarts
	total.ChargedCPUHours = (total.MeasuredCPUSeconds + *cpuAllowance) / 3600
	total.ChargedHostHours = (total.MeasuredHostSeconds + *hostAllowance) / 3600
	output := json.NewEncoder(os.Stdout)
	output.SetIndent("", "  ")
	if err := output.Encode(total); err != nil {
		log.Fatal(err)
	}
}

func number(raw []byte) float64 {
	result, err := strconv.ParseFloat(string(raw), 64)
	if err != nil {
		log.Fatal(err)
	}
	return result
}
