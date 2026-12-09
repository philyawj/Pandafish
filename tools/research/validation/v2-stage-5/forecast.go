//go:build ignore

// Project the two-slot Stage 6 campaign from the Stage 5 integrated lane.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
	"time"
)

func main() {
	result := flag.String("result", "", "integrated match aggregate")
	wall := flag.Duration("play-wall", 0, "measured occupied host time including resumes")
	cpu := flag.Duration("play-cpu", 0, "measured aggregate CPU time including resumes")
	replayWall := flag.Duration("replay-wall", 0, "independent replay occupied host time")
	replayCPU := flag.Duration("replay-cpu", 0, "independent replay aggregate CPU time")
	flag.Parse()
	if *result == "" || *wall <= 0 || *cpu <= 0 || *replayWall <= 0 || *replayCPU <= 0 {
		log.Fatal("supply measured play and replay times for the complete sample")
	}
	var match struct {
		Reliable   bool
		Statistics struct {
			Score float64 `json:"score"`
			Lower float64 `json:"lower_95"`
		}
		Slots [2]struct {
			Timing struct {
				GameP95 time.Duration `json:"game_p95_ns"`
			}
			Pairs []struct{} `json:"complete_pairs"`
		}
	}
	raw, err := os.ReadFile(*result)
	if err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(raw, &match); err != nil {
		log.Fatal(err)
	}
	if !match.Reliable || match.Statistics.Score < .55 || match.Statistics.Lower <= .50 ||
		len(match.Slots[0].Pairs) != 16 || len(match.Slots[1].Pairs) != 16 ||
		match.Slots[0].Timing.GameP95 <= 0 || match.Slots[1].Timing.GameP95 <= 0 {
		log.Fatal("qualification projection requires both complete and reliable integrated shards")
	}

	const primaryGames, integratedGames = 384, 64
	const recoveryGames, reservedStarts = 96, 1200
	const scale = float64(primaryGames) / integratedGames
	// Stress play by 10% and include linear independent replay and fixed
	// setup. Bound recovery as if all retries happen in the slower slot.
	primaryWallHours := scale*(1.1*wall.Hours()+replayWall.Hours()) + time.Minute.Hours()
	primaryCPUHours := scale*(1.1*cpu.Hours()+replayCPU.Hours()) + time.Minute.Hours()
	slowP95 := max(match.Slots[0].Timing.GameP95, match.Slots[1].Timing.GameP95)
	recoveryWallHours := recoveryGames*1.1*slowP95.Hours() + recoveryGames*replayWall.Hours()/integratedGames
	// The qualified lane uses two single-worker processes per game.
	recoveryCPUHours := 2*recoveryGames*1.1*slowP95.Hours() + recoveryGames*replayCPU.Hours()/integratedGames
	launchAndReplay := 2 * primaryGames
	recoveryStarts := 2 * recoveryGames
	report := map[string]any{
		"primary_launches":                  primaryGames,
		"primary_independent_replays":       primaryGames,
		"recovery_replacements_and_replays": recoveryStarts,
		"campaign_charged_start_reserve":    launchAndReplay + recoveryStarts,
		"runtime_charged_start_reserve":     reservedStarts - launchAndReplay - recoveryStarts,
		"stressed_primary_host_hours":       primaryWallHours,
		"stressed_primary_cpu_hours":        primaryCPUHours,
		"stressed_recovery_host_hours":      recoveryWallHours,
		"stressed_recovery_cpu_hours":       recoveryCPUHours,
		"primary_and_recovery_fit":          primaryWallHours+recoveryWallHours <= 4.5 && primaryCPUHours+recoveryCPUHours <= 9,
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		log.Fatal(err)
	}
}
