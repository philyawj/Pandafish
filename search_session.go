package main

import (
	"context"
	"time"

	"github.com/corentings/chess/v2"
	"github.com/philyawj/Pandafish/internal/telemetry"
)

// A session exclusively lends its position and game table to one worker.
// The controller owns cancellation and receives the sole result.
type searchSession struct {
	cancel   context.CancelFunc
	result   searchResult
	done     <-chan searchResult
	hit      *ponderHit
	infinite bool
}

// Closing ready publishes the receipt time and wakes a parked worker. Only
// the controller sends a hit. The budget is immutable from session creation.
type ponderHit struct {
	ready  chan struct{}
	at     time.Time
	budget timeBudget
}

func startSearchSession(game *chess.Game, limits goLimits, budget timeBudget, started time.Time, table *transpositionTable) *searchSession {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan searchResult, 1)
	position := game.Position()
	history := repetitionHistory(game)
	session := &searchSession{cancel: cancel, done: done, infinite: limits.infinite}
	var hit *ponderHit
	if limits.ponder {
		hit = &ponderHit{ready: make(chan struct{}), budget: budget}
		session.hit = hit
	}
	go func() {
		worker := newSearcher(ctx, table, history)
		worker.ponder = hit
		moves := rootMoves(position, limits.searchMoves)
		if hit != nil && game.Outcome() != chess.NoOutcome {
			moves = nil
		}
		if hit == nil && budget.timed {
			worker.deadline = started.Add(budget.hard)
		}
		result := worker.iterate(position, moves, limits.depth, budget, started)
		finished := time.Now()
		result.ponder = validatedReply(game, result.move, result.reply)
		if hit != nil {
			hit.wait(ctx, &result, started, finished, table.generation)
		}
		done <- result
	}()
	return session
}

func (s *searchSession) ponderHit(at time.Time) {
	if s == nil || s.hit == nil {
		return
	}
	s.hit.at = at
	close(s.hit.ready)
	s.hit = nil
}

func (hit *ponderHit) wait(ctx context.Context, result *searchResult, started, finished time.Time, generation uint16) {
	select {
	case <-hit.ready:
	case <-ctx.Done():
	}
	metrics := &result.metrics
	select {
	case <-hit.ready:
		metrics.Timed = hit.budget.timed
		metrics.SoftMS = milliseconds(hit.budget.soft)
		metrics.HardMS = milliseconds(hit.budget.hard)
		metrics.PonderMS = milliseconds(max(0, hit.at.Sub(started)))
		metrics.ChargedMS = milliseconds(time.Since(hit.at))
		if metrics.PonderHit == nil {
			metrics.PonderHit = &telemetry.PonderProgress{
				Generation: generation, Depth: metrics.Depth, Nodes: metrics.Nodes, Parked: true,
			}
		}
	default:
		metrics.PonderMS = milliseconds(time.Since(started))
	}
	metrics.PonderWorkMS = min(metrics.PonderMS, milliseconds(finished.Sub(started)))
}

func milliseconds(duration time.Duration) float64 {
	return float64(duration) / float64(time.Millisecond)
}

// Reapply the chosen move against the actual game, including draw history.
// Use the legal move generator to validate the reply separately from search.
func validatedReply(game *chess.Game, move string, reply uint16) string {
	if reply == 0 || game.Outcome() != chess.NoOutcome {
		return ""
	}
	line := game.Clone()
	if err := line.PushNotationMove(move, chess.UCINotation{}, nil); err != nil || line.Outcome() != chess.NoOutcome {
		return ""
	}
	for _, legal := range line.Position().ValidMoves() {
		if encodeMove(legal) == reply {
			return legal.String()
		}
	}
	return ""
}

func (s *searchSession) pending() <-chan searchResult {
	if s == nil {
		return nil
	}
	return s.done
}

func (s *searchSession) complete(result searchResult) {
	s.result, s.done = result, nil
}

func (s *searchSession) stop() searchResult {
	s.cancel()
	if s.done != nil {
		s.complete(<-s.done)
	}
	return s.result
}
