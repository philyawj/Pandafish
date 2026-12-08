package main

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type rssEvidence struct {
	Cadence time.Duration `json:"cadence_ns,omitempty"`
	Samples int           `json:"samples,omitempty"`
	PeakKiB [2]int        `json:"peak_kib_white_black,omitempty"`
	Error   string        `json:"error,omitempty"`
	CPU     time.Duration `json:"sampler_cpu_ns,omitempty"`
}

func sampleRSS(ctx context.Context, pids [2]int, every time.Duration) rssEvidence {
	r := rssEvidence{Cadence: every}
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		sampleCtx, cancel := context.WithTimeout(ctx, every)
		cmd := exec.CommandContext(sampleCtx, "/bin/ps", "-o", "pid=,rss=", "-p", fmt.Sprintf("%d,%d", pids[0], pids[1]))
		out, err := cmd.Output()
		cancel()
		if state := cmd.ProcessState; state != nil {
			r.CPU += state.UserTime() + state.SystemTime()
		}
		if ctx.Err() != nil {
			return r
		}
		if err != nil {
			r.Error = err.Error()
			return r
		}
		fields := strings.Fields(string(out))
		if len(fields) != 4 {
			r.Error = "missing process RSS"
			return r
		}
		var found [2]bool
		for i := 0; i < len(fields); i += 2 {
			pid, pidErr := strconv.Atoi(fields[i])
			rss, rssErr := strconv.Atoi(fields[i+1])
			if pidErr != nil || rssErr != nil || rss <= 0 {
				r.Error = "invalid process RSS"
				return r
			}
			for side, expected := range pids {
				if pid == expected {
					found[side] = true
					r.PeakKiB[side] = max(r.PeakKiB[side], rss)
				}
			}
		}
		if !found[0] || !found[1] {
			r.Error = "missing process RSS"
			return r
		}
		r.Samples++
		select {
		case <-ctx.Done():
			return r
		case <-ticker.C:
		}
	}
}
