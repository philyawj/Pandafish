// Package rulesoracle adapts the pinned Stockfish development executable.
// It has no dependency on Pandafish's chess module.
package rulesoracle

import (
	"bufio"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type Oracle struct {
	cmd    *exec.Cmd
	cancel context.CancelFunc
	input  io.WriteCloser
	output *bufio.Scanner
}

type Position struct {
	FEN     string
	Checked bool
	Moves   map[string]uint64
	Nodes   uint64
}

func Open(ctx context.Context, path, expectedSHA256 string) (*Oracle, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	f.Close()
	if err != nil {
		return nil, err
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != expectedSHA256 {
		return nil, fmt.Errorf("Stockfish oracle SHA-256 %s, expected %s", got, expectedSHA256)
	}

	ctx, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(ctx, path)
	cmd.WaitDelay = time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		in.Close()
		return nil, err
	}
	cmd.Stderr = os.Stderr
	if err = cmd.Start(); err != nil {
		cancel()
		in.Close()
		out.Close()
		return nil, err
	}
	return &Oracle{cmd: cmd, cancel: cancel, input: in, output: bufio.NewScanner(out)}, nil
}

// Inspect returns Stockfish's FEN and checkers after position replay, and its
// divided perft. All callers must bound the parent context.
func (o *Oracle) Inspect(position string, depth int) (Position, error) {
	var p Position
	if !strings.HasPrefix(position, "position ") || strings.ContainsAny(position, "\r\n") || depth < 1 || depth > 4 {
		return p, fmt.Errorf("invalid oracle query")
	}
	ioDeadline := time.AfterFunc(4*time.Second, o.cancel)
	defer ioDeadline.Stop()
	if _, err := fmt.Fprintf(o.input, "%s\nd\ngo perft %d\n", position, depth); err != nil {
		return p, err
	}
	p.Moves = make(map[string]uint64)
	var checkers bool
	var sum uint64
	for o.output.Scan() {
		line := o.output.Text()
		if rest, ok := strings.CutPrefix(line, "Fen: "); ok {
			p.FEN = strings.TrimSpace(rest)
			continue
		}
		if rest, ok := strings.CutPrefix(line, "Checkers:"); ok {
			checkers, p.Checked = true, strings.TrimSpace(rest) != ""
			continue
		}
		if rest, ok := strings.CutPrefix(line, "Nodes searched: "); ok {
			count, err := strconv.ParseUint(strings.TrimSpace(rest), 10, 64)
			if err != nil || sum != count || len(strings.Fields(p.FEN)) != 6 || !checkers {
				return p, fmt.Errorf("invalid Stockfish response: FEN %q, checks %v, nodes %q (sum %d)", p.FEN, checkers, rest, sum)
			}
			p.Nodes = count
			return p, nil
		}
		if move, count, ok := strings.Cut(line, ": "); ok && (len(move) == 4 || len(move) == 5) && p.FEN != "" {
			n, err := strconv.ParseUint(strings.TrimSpace(count), 10, 64)
			// The board diagnostics also have short labels such as Key.
			if err == nil {
				if _, exists := p.Moves[move]; exists {
					return p, fmt.Errorf("duplicate perft move %q", move)
				}
				p.Moves[move] = n
				sum += n
			}
		}
	}
	return p, fmt.Errorf("Stockfish output closed before perft total: %v", o.output.Err())
}

func (o *Oracle) Close() error {
	o.input.Close()
	defer o.cancel()
	return o.cmd.Wait()
}
