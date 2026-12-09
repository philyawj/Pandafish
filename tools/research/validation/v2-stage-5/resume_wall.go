//go:build ignore

// Derive conservative occupied host time from separately timed resume slots.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type interval struct {
	start, end time.Time
}

func main() {
	dir := flag.String("dir", "", "stage evidence directory")
	other := flag.Int("other-seconds", 0, "additional host allowance for receipts outside match naming")
	flag.Parse()
	if *dir == "" || *other < 0 {
		log.Fatal("supply an evidence directory and a nonnegative allowance")
	}
	paths, err := filepath.Glob(filepath.Join(*dir, "*-resume-*-slot-*.txt"))
	if err != nil {
		log.Fatal(err)
	}
	spans := make([]interval, 0, len(paths))
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
		start, beginErr := time.Parse(time.UnixDate, lines[0])
		end, endErr := time.Parse(time.UnixDate, lines[len(lines)-1])
		if beginErr != nil || endErr != nil || !end.After(start) {
			log.Fatalf("incomplete resume receipt: %s", path)
		}
		spans = append(spans, interval{start, end})
	}
	slices.SortFunc(spans, func(a, b interval) int { return a.start.Compare(b.start) })
	total := time.Duration(0)
	var merged interval
	for _, span := range spans {
		if !span.start.After(merged.end) {
			if span.end.After(merged.end) {
				merged.end = span.end
			}
			continue
		}
		if !merged.start.IsZero() {
			total += merged.end.Sub(merged.start) + time.Second
		}
		merged = span
	}
	if !merged.start.IsZero() {
		total += merged.end.Sub(merged.start) + time.Second
	}
	fmt.Println(int(total.Seconds()) + *other)
}
