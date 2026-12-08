package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/corentings/chess/v2"
)

type clockProfile struct {
	BaseMS      int64 `json:"base_ms"`
	IncrementMS int64 `json:"increment_ms"`
	MaxPlies    int   `json:"watchdog_plies"`
	RSSMS       int   `json:"rss_sample_ms,omitempty"`
}

type clockTurn struct {
	Side     int              `json:"side"`
	Before   [2]time.Duration `json:"before_ns"`
	After    [2]time.Duration `json:"after_ns"`
	Elapsed  time.Duration    `json:"elapsed_ns"`
	Command  string           `json:"command"`
	Response string           `json:"response,omitempty"`
	Move     string           `json:"move,omitempty"`
	Fault    string           `json:"fault,omitempty"`
	Detail   string           `json:"detail,omitempty"`
}

type incrementGame struct {
	Result    string           `json:"result"`
	Ending    string           `json:"ending"`
	Turns     []clockTurn      `json:"turns"`
	FinalFEN  string           `json:"final_fen,omitempty"`
	Processes [2]processRecord `json:"processes"` // White, black.
	PGN       string           `json:"pgn,omitempty"`
	RSS       *rssEvidence     `json:"rss,omitempty"`
}

func claimCurrentDraw(game *chess.Game) {
	if game.Outcome() != chess.NoOutcome {
		return
	}
	for _, method := range game.EligibleDraws() {
		if method == chess.ThreefoldRepetition || method == chess.FiftyMoveRule {
			_ = game.Draw(method)
			return
		}
	}
}

func clockCommand(clocks [2]time.Duration, incrementMS int64) string {
	// Round down at the wire only. Charge using full duration precision.
	return fmt.Sprintf("go wtime %d btime %d winc %d binc %d",
		clocks[0].Milliseconds(), clocks[1].Milliseconds(), incrementMS, incrementMS)
}

func turnFault(err error) string {
	switch {
	case errors.Is(err, errUCIDeadline):
		return "flag"
	case errors.Is(err, errUCIExit):
		return "crash"
	default:
		return "protocol"
	}
}

func applyClockTurn(turn *clockTurn, increment time.Duration) {
	turn.After = turn.Before
	turn.After[turn.Side] = max(0, turn.Before[turn.Side]-turn.Elapsed)
	if turn.Elapsed >= turn.Before[turn.Side] && turn.Fault == "" {
		turn.Fault = "flag"
	}
	if turn.Fault == "" {
		turn.After[turn.Side] += increment
	}
}

func playIncrement(parent context.Context, watchdog time.Duration, engines [2]string, options [2]map[string]string,
	opening []string, profile clockProfile, saveTurn func(clockTurn) error) (record incrementGame) {
	ctx, cancel := context.WithTimeout(parent, watchdog)
	defer cancel()
	record.Result = "*"
	game, err := newGame(opening)
	if err != nil {
		record.Ending = "opening: " + err.Error()
		return
	}
	history := append([]string(nil), opening...)
	claimCurrentDraw(game)
	if game.Outcome() != chess.NoOutcome {
		record.Ending = "terminal opening"
		return
	}
	var players [2]*engine
	defer func() {
		for side, e := range players {
			if e != nil {
				record.Processes[side] = e.close()
			}
		}
		record.FinalFEN = game.FEN()
		record.PGN = game.String()
	}()
	for side := range engines {
		players[side], record.Processes[side], err = launchEngine(ctx, engines[side], options[side], true)
		if err != nil {
			record.Ending = "startup: " + err.Error()
			if parent.Err() != nil {
				record.Ending = "interrupted"
			}
			return
		}
	}
	if profile.RSSMS > 0 {
		sampleCtx, stop := context.WithCancel(ctx)
		evidence := make(chan rssEvidence, 1)
		go func() {
			evidence <- sampleRSS(sampleCtx, [2]int{players[0].cmd.Process.Pid, players[1].cmd.Process.Pid},
				time.Duration(profile.RSSMS)*time.Millisecond)
		}()
		defer func() {
			stop()
			rss := <-evidence
			record.RSS = &rss
		}()
	}

	base := time.Duration(profile.BaseMS) * time.Millisecond
	increment := time.Duration(profile.IncrementMS) * time.Millisecond
	clocks := [2]time.Duration{base, base}
	for game.Outcome() == chess.NoOutcome {
		switch {
		case parent.Err() != nil:
			record.Ending = "interrupted"
			return
		case ctx.Err() != nil, len(history) >= profile.MaxPlies:
			record.Ending = "watchdog"
			return
		}
		side := len(history) % 2
		command := clockCommand(clocks, profile.IncrementMS)
		reply, err := players[side].search(history, command, clocks[side])
		turn := clockTurn{Side: side, Before: clocks, Elapsed: reply.elapsed, Command: command, Response: reply.raw, Move: reply.move}
		if err != nil {
			if parent.Err() != nil {
				record.Ending = "interrupted"
				return
			}
			if ctx.Err() != nil {
				record.Ending = "watchdog"
				return
			}
			turn.Fault, turn.Detail = turnFault(err), err.Error()
		} else if reply.elapsed < clocks[side] {
			if err := game.PushNotationMove(reply.move, chess.UCINotation{}, nil); err != nil {
				turn.Fault, turn.Detail = "illegal move", err.Error()
			} else {
				history = append(history, reply.move)
			}
		}
		applyClockTurn(&turn, increment)
		clocks = turn.After
		record.Turns = append(record.Turns, turn)
		if err := saveTurn(turn); err != nil {
			record.Ending = "evidence write: " + err.Error()
			return
		}
		if turn.Fault != "" {
			record.Ending = turn.Fault
			if turn.Fault == "flag" && cannotMateByMaterial(game.Position(), game.Position().Turn().Other()) {
				record.Ending = "flag with insufficient mating material"
				_ = game.Draw(chess.DrawOffer)
			} else {
				game.Resign(game.Position().Turn())
			}
			break
		}
		claimCurrentDraw(game)
	}
	if record.Ending == "" {
		record.Ending = game.Method().String()
	}
	record.Result = game.Outcome().String()
	game.AddTagPair("Termination", record.Ending)
	return
}

// Material cases where a side cannot mate even with the opponent's help.
// Other forms of dead position are addressed in the independent audit.
func cannotMateByMaterial(p *chess.Position, side chess.Color) bool {
	var ownBishops, ownKnights, otherNonKings, otherNonQueens int
	bishopColors := [2]bool{}
	var allNonKings, allBishops int
	for sq, piece := range p.Board().SquareMap() {
		kind := piece.Type()
		if kind == chess.King {
			continue
		}
		allNonKings++
		if kind == chess.Bishop {
			allBishops++
			bishopColors[(int(sq.Rank())+int(sq.File()))%2] = true
		}
		if piece.Color() != side {
			otherNonKings++
			if kind != chess.Queen {
				otherNonQueens++
			}
			continue
		}
		switch kind {
		case chess.Bishop:
			ownBishops++
		case chess.Knight:
			ownKnights++
		default:
			return false
		}
	}
	switch {
	case ownBishops+ownKnights == 0:
		return true
	case ownKnights == 1 && ownBishops == 0:
		return otherNonQueens == 0
	case ownKnights == 0:
		return otherNonKings == 0 && !(bishopColors[0] && bishopColors[1]) ||
			allNonKings == allBishops && !(bishopColors[0] && bishopColors[1])
	}
	return false
}

func validGameResult(result string) bool {
	return result == "1-0" || result == "0-1" || result == "1/2-1/2"
}

func gameFault(ending string) bool {
	return ending == "crash" || ending == "protocol" || ending == "illegal move" || strings.HasPrefix(ending, "flag")
}
