package main

import (
	"context"
	"time"

	"github.com/corentings/chess/v2"
)

// A session exclusively lends its position and game table to one worker.
// The controller owns cancellation and receives the sole result.
type searchSession struct {
	cancel context.CancelFunc
	result searchResult
	done   <-chan searchResult
	limits goLimits
}

func startSearchSession(game *chess.Game, limits goLimits, budget timeBudget, started time.Time, table *transpositionTable) *searchSession {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan searchResult, 1)
	position := game.Position()
	history := repetitionHistory(game)
	go func() {
		done <- iterativeSearchWithHistory(ctx, position, limits, budget, started, table, history)
	}()
	return &searchSession{cancel: cancel, done: done, limits: limits}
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
