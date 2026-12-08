//go:build ignore

// Reproduce the single-slot Stage 2 resource and capacity analysis.
// Run from the repository root with the original native run directories.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type stats struct {
	Bins  [5]int  `json:"bins"`
	Score float64 `json:"score"`
	SD    float64 `json:"sample_sd"`
	Lower float64 `json:"lower_95"`
	Upper float64 `json:"upper_95"`
}

type timing struct {
	GameMedian  int64 `json:"game_median_ns"`
	GameP95     int64 `json:"game_p95_ns"`
	GameMax     int64 `json:"game_max_ns"`
	MoveP95     int64 `json:"move_p95_ns"`
	MoveP99     int64 `json:"move_p99_ns"`
	MoveMax     int64 `json:"move_max_ns"`
	MinMargin   int64 `json:"minimum_pre_increment_margin_ns"`
	RSSPeakKiB  int   `json:"peak_sampled_rss_kib"`
	RSSSamples  int   `json:"rss_sample_count"`
	RSSMissing  int   `json:"games_missing_rss"`
	ForcedExits int   `json:"forced_exits"`
}

type pair struct {
	PairID   int    `json:"pair"`
	Attempts [2]int `json:"attempt_ids_black_white"`
}

type report struct {
	Starts   int    `json:"starts"`
	Planned  int    `json:"planned_pairs"`
	CPU      int64  `json:"charged_cpu_ns"`
	Wall     int64  `json:"charged_wall_ns"`
	Pairs    []pair `json:"complete_pairs"`
	Wins     int    `json:"wins"`
	Draws    int    `json:"draws"`
	Losses   int    `json:"losses"`
	Faults   int    `json:"faults"`
	Excluded int    `json:"excluded_attempts"`
	Stats    stats  `json:"statistics"`
	Timing   timing `json:"timing"`
}

type accounting struct {
	CPU  float64 `json:"cpu_seconds"`
	Wall float64 `json:"wall_seconds"`
}

type attempt struct {
	CPU  int64 `json:"cpu_ns"`
	Wall int64 `json:"wall_ns"`
	Game struct {
		Ending string `json:"ending"`
		Turns  []struct {
			Side    int      `json:"side"`
			Before  [2]int64 `json:"before_ns"`
			Elapsed int64    `json:"elapsed_ns"`
		} `json:"turns"`
		Processes [2]struct {
			CPU  int64  `json:"cpu_ns"`
			Exit string `json:"exit"`
		} `json:"processes"`
	} `json:"game"`
}

type observation struct {
	Profile       string         `json:"profile"`
	Summary       report         `json:"runner_report"`
	Match         accounting     `json:"match_outer"`
	Replay        accounting     `json:"replay_outer"`
	WhiteFirst    [2]int         `json:"first_color_counts_black_white"`
	Endings       map[string]int `json:"endings"`
	Unexpected    int            `json:"nonzero_process_exits"`
	Moves         int            `json:"moves"`
	MinPly        int            `json:"min_game_turns"`
	MaxPly        int            `json:"max_game_turns"`
	MaxClockShare float64        `json:"maximum_clock_share"`
	PairWall      []float64      `json:"mean_game_wall_seconds_by_pair"`
	PairCPU       []float64      `json:"mean_game_cpu_seconds_by_pair"`
	ReplayPassed  bool           `json:"replay_passed"`
	FailedAudits  int            `json:"failed_audit_records"`
	EngineCPU     float64        `json:"engine_cpu_seconds"`
}

func readJSON(path string, dst any) {
	b, err := os.ReadFile(path)
	check(err)
	check(json.Unmarshal(b, dst))
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func readTime(path string) accounting {
	b, err := os.ReadFile(path)
	check(err)
	var result accounting
	found := map[string]bool{}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) != 2 || (f[0] != "real" && f[0] != "user" && f[0] != "sys") {
			continue
		}
		x, err := strconv.ParseFloat(f[1], 64)
		check(err)
		found[f[0]] = true
		if f[0] == "real" {
			result.Wall = x
		} else {
			result.CPU += x
		}
	}
	if len(found) != 3 {
		panic("incomplete time record " + path)
	}
	return result
}

func run(base, name, profile string) observation {
	dir := filepath.Join(base, name)
	o := observation{Profile: profile, Endings: map[string]int{}}
	readJSON(filepath.Join(dir, "increment-summary.json"), &o.Summary)
	o.Match = readTime(filepath.Join(base, "qualification", name+".time"))
	o.Replay = readTime(filepath.Join(base, "qualification", name+"-audit.time"))
	paths, err := filepath.Glob(filepath.Join(dir, "replay-*.json"))
	check(err)
	for _, path := range paths {
		var audit struct {
			Complete bool           `json:"complete"`
			Attempts map[int]string `json:"attempts"`
		}
		readJSON(path, &audit)
		passed := audit.Complete && len(audit.Attempts) == 2*len(o.Summary.Pairs)
		for _, verdict := range audit.Attempts {
			passed = passed && verdict == "pass"
		}
		if passed {
			o.ReplayPassed = true
		} else {
			o.FailedAudits++
		}
	}
	for _, pair := range o.Summary.Pairs {
		first := 0
		if pair.Attempts[1] < pair.Attempts[0] {
			first = 1
		}
		o.WhiteFirst[first]++
		var cpu, wall int64
		for _, id := range pair.Attempts {
			var a attempt
			readJSON(filepath.Join(dir, fmt.Sprintf("result-%06d.json", id)), &a)
			cpu += a.CPU
			wall += a.Wall
			o.Endings[a.Game.Ending]++
			for _, p := range a.Game.Processes {
				o.EngineCPU += float64(p.CPU) / 1e9
				if p.Exit != "exit status 0" {
					o.Unexpected++
				}
			}
			n := len(a.Game.Turns)
			if o.Moves == 0 || n < o.MinPly {
				o.MinPly = n
			}
			o.MaxPly = max(o.MaxPly, n)
			o.Moves += n
			for _, t := range a.Game.Turns {
				share := float64(t.Elapsed) / float64(t.Before[t.Side])
				o.MaxClockShare = max(o.MaxClockShare, share)
			}
		}
		o.PairWall = append(o.PairWall, float64(wall)/2e9)
		o.PairCPU = append(o.PairCPU, float64(cpu)/2e9)
	}
	return o
}

func upper95(values []float64) (mean, sd, upper float64) {
	var critical float64
	switch len(values) {
	case 4:
		critical = 2.3533634348018273
	case 8:
		critical = 1.894578605061305
	default:
		panic("capacity analysis requires four or eight complete pairs")
	}
	n := float64(len(values))
	for _, x := range values {
		mean += x / n
	}
	for _, x := range values {
		sd += (x - mean) * (x - mean)
	}
	sd = math.Sqrt(sd / (n - 1))
	return mean, sd, mean + critical*sd/math.Sqrt(n)
}

func main() {
	capacityRun := flag.String("capacity", "", "Confirmation run directory selected for a forecast")
	fixtureStarts := flag.Int("fixture-starts", 0, "Additional conservatively charged validation fixture starts")
	flag.Parse()
	if flag.NArg() != 1 {
		panic("pass the Stage 2 local run root")
	}
	base := flag.Arg(0)
	profiles := [][2]string{
		{"pilot-screen", "5+0.05"},
		{"pilot-confirm", "10+0.1"},
		{"pilot-confirm-clean", "10+0.1 clean repeat"},
		{"practical-3plus2", "3+2"},
		{"practical-low", "0.08+0.005"},
		{"practical-low-clean", "0.08+0.005 clean repeat"},
	}
	runs := make(map[string]observation)
	cpu, wall, starts := 0.0, 0.0, 0
	for _, profile := range profiles {
		if _, err := os.Stat(filepath.Join(base, profile[0], "increment-summary.json")); os.IsNotExist(err) {
			continue
		} else {
			check(err)
		}
		o := run(base, profile[0], profile[1])
		runs[profile[0]] = o
		cpu += o.Match.CPU + o.Replay.CPU
		wall += o.Match.Wall + o.Replay.Wall
		starts += o.Summary.Starts
	}
	failedAudit := readTime(filepath.Join(base, "qualification", "pilot-screen-audit-failed.time"))
	cpu += failedAudit.CPU
	wall += failedAudit.Wall
	type topology struct {
		Slots    [2]observation     `json:"slots"`
		Outer    accounting         `json:"outer_match"`
		Compare  map[string]float64 `json:"comparison"`
		Forecast map[string]float64 `json:"forecast,omitempty"`
	}
	topologies := map[string]topology{}
	for _, entry := range [][3]string{
		{"two-screen", "5+0.05", "pilot-screen"},
		{"two-confirm", "10+0.1", "pilot-confirm"},
	} {
		lane, profile, single := entry[0], entry[1], entry[2]
		parentTime := filepath.Join(base, "qualification", lane+".time")
		if _, err := os.Stat(parentTime); os.IsNotExist(err) {
			continue
		} else {
			check(err)
		}
		slots := [2]observation{run(base, lane+"-slot-1", profile), run(base, lane+"-slot-2", profile)}
		outer := readTime(parentTime)
		t := topology{Slots: slots, Outer: outer}
		serial := runs[single]
		referenceWall := serial.Match.Wall
		if lane == "two-confirm" {
			referenceWall = serial.EngineCPU
			t.Forecast = forecastTwoSlots(slots, outer)
		}
		t.Compare = map[string]float64{
			"throughput_gain_fraction": referenceWall/outer.Wall - 1,
			"cpu_increase_fraction":    outer.CPU/serial.Match.CPU - 1,
			"p99_increase_fraction": float64(max(slots[0].Summary.Timing.MoveP99, slots[1].Summary.Timing.MoveP99))/
				float64(serial.Summary.Timing.MoveP99) - 1,
		}
		topologies[lane] = t
		cpu += outer.CPU + slots[0].Replay.CPU + slots[1].Replay.CPU
		wall += outer.Wall + slots[0].Replay.Wall + slots[1].Replay.Wall
		starts += slots[0].Summary.Starts + slots[1].Summary.Starts
	}
	data := map[string]any{
		"observations": runs, "two_slot": topologies, "screen_failed_audit_outer": failedAudit,
		"new_cpu_hours": cpu / 3600, "new_host_hours": wall / 3600, "new_starts": starts,
		"cumulative_measured_cpu_hours":  (896.82 + cpu) / 3600,
		"cumulative_measured_host_hours": (23.60 + wall) / 3600,
		"cumulative_native_starts":       5 + starts,
		// Retain the previous debit and reserve 0.04 CPU-hours for the
		// resumed validation and short diagnostic jobs before rounding.
		"cumulative_charged_cpu_hours":  math.Ceil((.30+cpu/3600+.04)*100) / 100,
		"cumulative_charged_host_hours": math.Ceil((.01+wall/3600)*100) / 100,
		"cumulative_charged_starts":     205 + *fixtureStarts + starts,
	}
	if *capacityRun != "" {
		long, ok := runs[*capacityRun]
		if !ok {
			panic("missing capacity run " + *capacityRun)
		}
		data["capacity_run"] = *capacityRun
		data["forecast"] = forecast(long)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	check(enc.Encode(data))
}

func forecastTwoSlots(slots [2]observation, outer accounting) map[string]float64 {
	var slotUpperWall, slotUpperCPU [2]float64
	var replayWall, replayCPU float64
	for i, slot := range slots {
		_, _, wall := upper95(slot.PairWall)
		_, _, cpu := upper95(slot.PairCPU)
		n := float64(slot.Summary.Starts)
		slotUpperWall[i] = wall + max(slot.Match.Wall-float64(slot.Summary.Wall)/1e9, 0)/n
		slotUpperCPU[i] = cpu + max(slot.Match.CPU-float64(slot.Summary.CPU)/1e9, 0)/n
		replayWall += slot.Replay.Wall
		replayCPU += slot.Replay.CPU
	}
	groupWall := max(outer.Wall-max(slots[0].Match.Wall, slots[1].Match.Wall), 0) + replayWall
	groupCPU := max(outer.CPU-slots[0].Match.CPU-slots[1].Match.CPU, 0) + replayCPU
	groupN := float64(slots[0].Summary.Starts + slots[1].Summary.Starts)
	wall, cpu := max(slotUpperWall[0], slotUpperWall[1]), slotUpperCPU[0]+slotUpperCPU[1]
	baseWall := 192*wall + 384*groupWall/groupN + 60
	baseCPU := 192*cpu + 384*groupCPU/groupN + 60
	stressWall, stressCPU := baseWall+19.2*wall, baseCPU+19.2*cpu
	return map[string]float64{
		"baseline_384_wall_hours":      baseWall / 3600,
		"baseline_384_cpu_hours":       baseCPU / 3600,
		"stressed_384_wall_hours":      stressWall / 3600,
		"stressed_384_cpu_hours":       stressCPU / 3600,
		"stressed_recovery_host_hours": 4.5 - stressWall/3600,
		"stressed_recovery_cpu_hours":  9 - stressCPU/3600,
		"stressed_recovery_game_capacity": max(0, min(96,
			math.Floor((4.5*3600-stressWall)/(1.1*wall/2+groupWall/groupN)),
			math.Floor((9*3600-stressCPU)/(1.1*cpu/2+groupCPU/groupN)))),
	}
}

func forecast(long observation) map[string]float64 {
	n := float64(long.Summary.Starts)
	mean, sd, upperWall := upper95(long.PairWall)
	meanCPU, _, upperCPU := upper95(long.PairCPU)
	overheadWall := max(long.Match.Wall-float64(long.Summary.Wall)/1e9, 0) + long.Replay.Wall
	overheadCPU := max(long.Match.CPU-float64(long.Summary.CPU)/1e9, 0) + long.Replay.CPU
	baseWall, baseCPU := upperWall+overheadWall/n, upperCPU+overheadCPU/n
	stressWall, stressCPU := 1.10*upperWall+overheadWall/n, 1.10*upperCPU+overheadCPU/n
	return map[string]float64{
		"confirmation_mean_game_seconds":     mean,
		"confirmation_pair_wall_sd_seconds":  sd,
		"confirmation_mean_game_cpu_seconds": meanCPU,
		"pair_upper_game_wall_seconds":       upperWall,
		"pair_upper_game_cpu_seconds":        upperCPU,
		"overhead_wall_seconds_per_game":     overheadWall / n,
		"overhead_cpu_seconds_per_game":      overheadCPU / n,
		"baseline_384_wall_hours":            (384*baseWall + 60) / 3600,
		"baseline_384_cpu_hours":             (384*baseCPU + 60) / 3600,
		"stressed_384_wall_hours":            (384*stressWall + 60) / 3600,
		"stressed_384_cpu_hours":             (384*stressCPU + 60) / 3600,
		"stressed_recovery_host_hours":       4.5 - (384*stressWall+60)/3600,
		"stressed_recovery_cpu_hours":        9 - (384*stressCPU+60)/3600,
		"stressed_recovery_game_capacity": max(0, min(96,
			math.Floor((4.5*3600-384*stressWall-60)/stressWall),
			math.Floor((9*3600-384*stressCPU-60)/stressCPU))),
	}
}
