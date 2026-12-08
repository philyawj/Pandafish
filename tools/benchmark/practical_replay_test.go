package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/philyawj/Pandafish/internal/rulesoracle"
)

// TestPracticalReplay checks all recorded moves of a watchdog-limited
// practical safety run, outside the complete-pair qualification path.
func TestPracticalReplay(t *testing.T) {
	dir := os.Getenv("PANDAFISH_PRACTICAL_RUN")
	if dir == "" {
		t.Skip("set PANDAFISH_PRACTICAL_RUN to an archived increment run")
	}
	j, err := loadJournal(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	o, err := rulesoracle.Open(ctx, os.Getenv("PANDAFISH_STOCKFISH"), os.Getenv("PANDAFISH_STOCKFISH_SHA256"))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	defer cancel()
	defer func() {
		if err := o.Close(); err != nil {
			t.Error(err)
		}
	}()

	type checkedAttempt struct {
		ID             int           `json:"id"`
		CandidateWhite bool          `json:"candidate_white"`
		Turns          int           `json:"audited_turns"`
		OriginalEnding string        `json:"original_ending"`
		Result         string        `json:"result"`
		MaxElapsed     time.Duration `json:"max_move_ns"`
		MinimumMargin  time.Duration `json:"minimum_pre_increment_margin_ns"`
		PeakRSSKiB     int           `json:"peak_sampled_rss_kib"`
	}
	var checked []checkedAttempt
	for _, a := range j.attempts {
		if a.result == nil {
			t.Fatalf("missing result for practical attempt %d", a.start.ID)
		}
		g := a.result.Game
		c := checkedAttempt{
			ID: a.start.ID, CandidateWhite: a.start.CandidateWhite,
			Turns: len(g.Turns), OriginalEnding: g.Ending, Result: g.Result,
		}
		if g.Result == "*" && g.Ending == "watchdog" {
			// The watchdog is an external stop. Verify that the saved
			// legal prefix remains nonterminal and ends without a claim.
			g.Ending = ""
		}
		if err := auditIncrementGame(o, g, j.tracePath(a.start.ID),
			j.manifest.Schedule[a.start.Pair-1].Opening, j.manifest.Profile); err != nil {
			t.Fatalf("practical attempt %d: %v", a.start.ID, err)
		}
		if g.RSS != nil {
			c.PeakRSSKiB = max(g.RSS.PeakKiB[0], g.RSS.PeakKiB[1])
		}
		for i, turn := range g.Turns {
			c.MaxElapsed = max(c.MaxElapsed, turn.Elapsed)
			margin := turn.Before[turn.Side] - turn.Elapsed
			if i == 0 || margin < c.MinimumMargin {
				c.MinimumMargin = margin
			}
		}
		checked = append(checked, c)
		t.Logf("practical attempt %d independently replayed %d turns (%s)", c.ID, c.Turns, c.OriginalEnding)
	}
	if len(checked) == 0 {
		t.Fatal("no practical game evidence")
	}
	if err := writeRunJSON(filepath.Join(dir, "practical-prefix-audit.json"), checked); err != nil {
		t.Fatal(err)
	}
}
