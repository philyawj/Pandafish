package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/corentings/chess/v2"
	"github.com/philyawj/Pandafish/internal/telemetry"
)

func main() {
	var trace *telemetry.Recorder
	if dir := os.Getenv(telemetry.Environment); dir != "" {
		var err error
		trace, err = telemetry.Open(dir)
		if err != nil {
			fmt.Fprintln(os.Stderr, "capture:", err)
			os.Exit(1)
		}
	}
	defer trace.Close()
	if err := runEngine(os.Stdin, telemetry.Output{Destination: os.Stdout, Recorder: trace}, trace); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type inputLine struct {
	text string
	err  error
	eof  bool
}

func run(in io.Reader, out io.Writer) error { return runEngine(in, out, nil) }

func runEngine(in io.Reader, out io.Writer, trace *telemetry.Recorder) (err error) {
	defer func() {
		status := "ok"
		if err != nil {
			status = "error"
		}
		if e := trace.Write("exit", status); err == nil {
			err = e
		}
	}()
	// Only this loop owns output and protocol state. The search worker owns its
	// position until joined; a replacement cannot race old position caches.
	lines, done := make(chan inputLine), make(chan struct{})
	defer close(done)
	go func() {
		scanner := bufio.NewScanner(in)
		for scanner.Scan() {
			line := scanner.Text()
			select {
			case lines <- inputLine{text: line}:
			case <-done:
				return
			}
			if fields := strings.Fields(line); len(fields) != 0 && fields[0] == "quit" {
				return
			}
		}
		select {
		case lines <- inputLine{eof: true, err: scanner.Err()}:
		case <-done:
		}
	}()
	game := chess.NewGame()
	table := newTable()
	var active *searchSession
	finish := func(emit bool, reason string) {
		if active == nil {
			return
		}
		result := active.stop()
		if emit {
			if reason != "" {
				result.metrics.Reason = reason
			}
			reportSearch(out, result)
			fmt.Fprintln(out, "bestmove", result.move)
		}
		active = nil
	}
	defer func() { finish(false, "") }()
	for {
		select {
		case result := <-active.pending():
			active.complete(result)
			if !active.limits.infinite && !active.limits.ponder {
				finish(true, "")
			}
		case line := <-lines:
			if line.eof {
				return line.err
			}
			_ = trace.Write("in", line.text) // Recording failures surface on exit; play continues.
			args := strings.Fields(line.text)
			if len(args) == 0 {
				continue
			}
			switch args[0] {
			case "uci":
				fmt.Fprintln(out, "id name Pandafish v1.0\nid author philyawj\nuciok")
			case "isready":
				fmt.Fprintln(out, "readyok")
			case "ucinewgame":
				finish(false, "")
				game = chess.NewGame()
				table.clear()
			case "position":
				next, err := parsePosition(args[1:])
				if err != nil {
					fmt.Fprintln(out, "info string invalid position:", err)
					continue
				}
				finish(false, "")
				game = next
			case "go":
				limits, err := parseGo(args[1:])
				var budget timeBudget
				if err == nil {
					budget, err = limits.budget(game.Position().Turn())
				}
				if err != nil {
					fmt.Fprintln(out, "info string invalid go:", err)
					continue
				}
				finish(false, "")
				active = startSearchSession(game, limits, budget, time.Now(), table)
			case "stop":
				finish(true, "stop")
			case "ponderhit":
				if active != nil && active.limits.ponder {
					limits := active.limits
					limits.ponder = false
					finish(false, "")
					if budget, err := limits.budget(game.Position().Turn()); err != nil {
						fmt.Fprintln(out, "info string invalid go:", err)
					} else {
						active = startSearchSession(game, limits, budget, time.Now(), table)
					}
				}
			case "quit":
				return nil
			}
		}
	}
}

func parsePosition(args []string) (*chess.Game, error) {
	game := chess.NewGame()
	switch {
	case len(args) >= 1 && args[0] == "startpos":
		args = args[1:]
	case len(args) >= 7 && args[0] == "fen":
		fen, err := chess.FEN(strings.Join(args[1:7], " "))
		if err != nil {
			return nil, err
		}
		game = chess.NewGame(fen)
		args = args[7:]
	default:
		return nil, fmt.Errorf("expected startpos or fen with six fields")
	}
	if len(args) > 0 {
		if args[0] != "moves" {
			return nil, fmt.Errorf("expected moves")
		}
		for _, move := range args[1:] {
			if err := game.PushNotationMove(move, chess.UCINotation{}, nil); err != nil {
				return nil, err
			}
		}
	}
	return game, nil
}
