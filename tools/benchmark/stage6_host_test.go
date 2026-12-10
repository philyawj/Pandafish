//go:build stage6qualification

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

type stage6Observation struct {
	idle                   float64
	wake, traceAge, margin time.Duration
	share                  float64
	haveMargin, haveShare  bool
	thermal, foreignChess  bool
}

type stage6HostGuard struct {
	low, saturated, thermal, foreign, unavailable int
	impairment                                    uint8
}

func (g *stage6HostGuard) observe(s stage6Observation) string {
	g.unavailable = 0
	if s.idle < 15 {
		g.low++
		g.impairment = (g.impairment << 1) & 7
		if s.wake > 100*time.Millisecond || s.traceAge > 3*time.Second ||
			s.haveMargin && s.margin <= 250*time.Millisecond || s.haveShare && s.share < .70 {
			g.impairment |= 1
		}
	} else {
		g.low, g.impairment = 0, 0
	}
	for _, counter := range []struct {
		active bool
		count  *int
	}{{s.idle < 5, &g.saturated}, {s.thermal, &g.thermal}, {s.foreignChess, &g.foreign}} {
		if counter.active {
			*counter.count++
		} else {
			*counter.count = 0
		}
	}
	switch {
	case g.thermal >= 3:
		return "sustained thermal capacity restriction"
	case g.foreign >= 3:
		return "sustained unplanned Stockfish workload"
	case g.saturated >= 5:
		return "sustained aggregate CPU saturation"
	case g.low >= 3 && bits.OnesCount8(g.impairment) >= 2:
		return "sustained low aggregate CPU availability with timing impairment"
	default:
		return ""
	}
}

func (g *stage6HostGuard) miss() bool {
	g.unavailable++
	g.low, g.impairment, g.saturated, g.thermal, g.foreign = 0, 0, 0, 0, 0
	return g.unavailable >= 3
}

var stage6Idle = regexp.MustCompile(`(?m)^CPU usage:.* ([0-9]+(?:\.[0-9]+)?)% idle`)
var stage6Thermal = regexp.MustCompile(`(?m)\b(CPU_Speed_Limit|CPU_Scheduler_Limit|CPU_Available_CPUs)\s*=\s*(\d+)`)
var stage6LowPower = regexp.MustCompile(`(?m)^\s*lowpowermode\s+1\s*$`)

func stage6CaptureHost(log *os.File, s *stage6Observation) (hard, unavailable error) {
	fmt.Fprintln(log, time.Now().UTC())
	defer log.Sync()
	read := func(path string, args ...string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return exec.CommandContext(ctx, path, args...).CombinedOutput()
	}
	power, err := read("/usr/bin/pmset", "-g", "batt")
	log.Write(power)
	if err != nil {
		return nil, fmt.Errorf("AC status unavailable: %w", err)
	}
	if !bytes.Contains(power, []byte("AC Power")) {
		return fmt.Errorf("AC power lost"), nil
	}
	mode, err := read("/usr/bin/pmset", "-g")
	if err != nil {
		return nil, fmt.Errorf("power mode unavailable: %w", err)
	}
	if stage6LowPower.Match(mode) {
		return fmt.Errorf("Low Power Mode active"), nil
	}
	thermal, err := read("/usr/bin/pmset", "-g", "therm")
	log.Write(thermal)
	if err != nil {
		return nil, fmt.Errorf("thermal status unavailable: %w", err)
	}
	for _, field := range stage6Thermal.FindAllSubmatch(thermal, -1) {
		value, _ := strconv.Atoi(string(field[2]))
		if string(field[1]) == "CPU_Available_CPUs" {
			s.thermal = s.thermal || value < 4
		} else {
			s.thermal = s.thermal || value < 80
		}
	}
	top, err := read("/usr/bin/top", "-l", "2", "-s", "1", "-n", "0")
	idle := stage6Idle.FindAllSubmatch(top, -1)
	if err != nil || len(idle) != 2 {
		return nil, fmt.Errorf("interval CPU availability unavailable: %v", err)
	}
	s.idle, _ = strconv.ParseFloat(string(idle[1][1]), 64)
	procs, err := read("/bin/ps", "-A", "-r", "-o", "%cpu=,ucomm=")
	if err != nil {
		return nil, fmt.Errorf("process status unavailable: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(string(procs)), "\n")
	for i, line := range lines {
		if i < 18 {
			fmt.Fprintln(log, strings.TrimRight(line, " \t"))
		}
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == "stockfish" {
			cpu, _ := strconv.ParseFloat(fields[0], 64)
			s.foreignChess = s.foreignChess || cpu > 10
		}
	}
	fmt.Fprintf(log, "policy idle=%.2f%% wake=%v trace_age=%v margin=%v margin_available=%t cpu_share=%.4f share_available=%t thermal=%t foreign_chess=%t\n",
		s.idle, s.wake, s.traceAge, s.margin, s.haveMargin, s.share, s.haveShare, s.thermal, s.foreignChess)
	return nil, nil
}

func stage6Preflight(log *os.File, controlled bool) error {
	samples := 1
	if controlled {
		samples = 3
	}
	for i := range samples {
		if i > 0 {
			time.Sleep(5 * time.Second)
		}
		var s stage6Observation
		if hard, unavailable := stage6CaptureHost(log, &s); hard != nil {
			return hard
		} else if unavailable != nil {
			return unavailable
		}
		if controlled && (s.idle < 20 || s.thermal || s.foreignChess) {
			return fmt.Errorf("host readiness outside policy: idle=%.2f%% thermal=%t foreign chess=%t", s.idle, s.thermal, s.foreignChess)
		}
	}
	return nil
}

func (g *stage6HostGuard) sample(log *os.File, controlled bool, s stage6Observation) error {
	if hard, unavailable := stage6CaptureHost(log, &s); hard != nil {
		return hard
	} else if unavailable != nil {
		fmt.Fprintln(log, unavailable)
		if g.miss() {
			return fmt.Errorf("three host monitoring samples unavailable: %w", unavailable)
		}
		return nil
	}
	if controlled {
		if reason := g.observe(s); reason != "" {
			return fmt.Errorf("%s", reason)
		}
	} else {
		g.unavailable = 0
	}
	return nil
}

// Read only resource fields and clock arithmetic. Move, outcome, actor and
// other competitive fields are neither decoded nor used by the monitor.
func (s *stage6Observation) lane(dir string, at time.Time) {
	starts, _ := filepath.Glob(filepath.Join(dir, "start-*.json"))
	if len(starts) == 0 {
		return
	}
	start := starts[len(starts)-1]
	id := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(start), "start-"), ".json")
	trace := filepath.Join(dir, "trace-"+id+".jsonl")
	result := filepath.Join(dir, "result-"+id+".json")
	if _, err := os.Stat(result); os.IsNotExist(err) {
		if info, err := os.Stat(trace); err == nil {
			s.traceAge = max(s.traceAge, at.Sub(info.ModTime()))
		} else if info, err := os.Stat(start); err == nil {
			s.traceAge = max(s.traceAge, at.Sub(info.ModTime()))
		}
	}
	if info, err := os.Stat(trace); err == nil && at.Sub(info.ModTime()) < 15*time.Second {
		s.readMargins(trace, info.Size())
	}
	results, _ := filepath.Glob(filepath.Join(dir, "result-*.json"))
	if len(results) != 0 {
		path := results[len(results)-1]
		if info, err := os.Stat(path); err == nil && at.Sub(info.ModTime()) < 60*time.Second {
			var timeUsed struct {
				CPU  time.Duration `json:"cpu_ns"`
				Wall time.Duration `json:"wall_ns"`
			}
			if data, err := os.ReadFile(path); err == nil && json.Unmarshal(data, &timeUsed) == nil && timeUsed.Wall >= 5*time.Second {
				share := float64(timeUsed.CPU) / float64(timeUsed.Wall)
				if !s.haveShare || share < s.share {
					s.share, s.haveShare = share, true
				}
			}
		}
	}
}

func (s *stage6Observation) readMargins(path string, size int64) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	var tail [8192]byte
	offset := max(0, size-int64(len(tail)))
	n, _ := f.ReadAt(tail[:min(size, int64(len(tail)))], offset)
	lines := bytes.Split(tail[:n], []byte{'\n'})
	if offset != 0 && len(lines) != 0 {
		lines = lines[1:]
	}
	for _, line := range lines[max(0, len(lines)-9):] {
		var turn struct {
			Side    int              `json:"side"`
			Before  [2]time.Duration `json:"before_ns"`
			Elapsed time.Duration    `json:"elapsed_ns"`
		}
		if json.Unmarshal(line, &turn) == nil && turn.Side >= 0 && turn.Side <= 1 && turn.Before[turn.Side] > 0 {
			margin := turn.Before[turn.Side] - turn.Elapsed
			if !s.haveMargin || margin < s.margin {
				s.margin, s.haveMargin = margin, true
			}
		}
	}
}

func TestStage6HostPolicy(t *testing.T) {
	for _, tc := range []struct {
		name string
		s    stage6Observation
		at   int
	}{
		{"normal availability with slow response", stage6Observation{idle: 50, wake: time.Second}, 0},
		{"low idle without impairment", stage6Observation{idle: 10}, 0},
		{"sustained impaired", stage6Observation{idle: 10, haveShare: true, share: .60}, 3},
		{"sustained saturation", stage6Observation{idle: 4}, 5},
		{"sustained thermal limit", stage6Observation{idle: 50, thermal: true}, 3},
		{"sustained unexpected chess", stage6Observation{idle: 50, foreignChess: true}, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var guard stage6HostGuard
			for i := 1; i <= 6; i++ {
				reason := guard.observe(tc.s)
				if reason != "" || i == tc.at {
					if i != tc.at || reason == "" {
						t.Fatalf("stop at sample %d, expected %d: %q", i, tc.at, reason)
					}
					return
				}
			}
		})
	}
	var guard stage6HostGuard
	for range 6 {
		if reason := guard.observe(stage6Observation{idle: 2, traceAge: 10 * time.Second}); reason != "" {
			t.Fatal(reason)
		}
		guard.observe(stage6Observation{idle: 60})
	}
	if guard.miss() || guard.miss() || !guard.miss() {
		t.Fatal("monitoring outage did not stop on the third consecutive sample")
	}
	guard.observe(stage6Observation{idle: 60})
	if guard.miss() {
		t.Fatal("available sample did not clear the outage streak")
	}
}
