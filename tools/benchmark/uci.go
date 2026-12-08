package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"
)

var errUCIDeadline = errors.New("UCI response timeout")
var errUCIExit = errors.New("engine exited")
var errUCIProtocol = errors.New("invalid UCI response")

type uciLine struct {
	text string
	at   time.Time
}

type processRecord struct {
	CPU      time.Duration `json:"cpu_ns"`
	Exit     string        `json:"exit"`
	Stderr   string        `json:"stderr,omitempty"`
	Forced   bool          `json:"forced,omitempty"`
	Identity []string      `json:"uci_identity,omitempty"`
}

type stderrCapture struct {
	bytes.Buffer
}

func (s *stderrCapture) Write(p []byte) (int, error) {
	const limit = 32 * 1024
	_, _ = s.Buffer.Write(p[:min(len(p), limit-s.Len())])
	return len(p), nil
}

// One game owns each process, pipe reader and command stream.
type engine struct {
	cmd       *exec.Cmd
	out       io.ReadCloser
	writer    io.WriteCloser
	lines     chan uciLine
	done      chan struct{}
	name      string
	stderr    stderrCapture
	log       processRecord
	readErr   error // Read after lines closes.
	readEnd   time.Time
	closed    bool
	forceKill bool
}

func startEngine(path string, options map[string]string) (*engine, error) {
	e, log, err := launchEngine(context.Background(), path, options, false)
	if err != nil && log.Stderr != "" {
		return nil, fmt.Errorf("%w: %s", err, log.Stderr)
	}
	return e, err
}

func launchEngine(ctx context.Context, path string, options map[string]string, strictClock bool) (*engine, processRecord, error) {
	e := &engine{
		cmd: exec.CommandContext(ctx, path), lines: make(chan uciLine, 128),
		done: make(chan struct{}),
	}
	e.cmd.Stderr = &e.stderr
	e.cmd.WaitDelay = 150 * time.Millisecond
	if strictClock {
		e.cmd.Env = append(os.Environ(), "GOMAXPROCS=1")
	}
	var err error
	e.writer, err = e.cmd.StdinPipe()
	if err != nil {
		return nil, e.log, err
	}
	e.out, err = e.cmd.StdoutPipe()
	if err != nil {
		e.writer.Close()
		return nil, e.log, err
	}
	if err = e.cmd.Start(); err != nil {
		e.writer.Close()
		e.out.Close()
		return nil, e.log, err
	}
	go e.readLines()

	fail := func(err error) (*engine, processRecord, error) {
		return nil, e.close(), err
	}
	deadline := time.Now().Add(5 * time.Second)
	if err = e.send(deadline, "uci"); err != nil {
		return fail(fmt.Errorf("handshake: %w", err))
	}
	advertised := map[string]bool{}
	for {
		line, err := e.nextLine(deadline)
		if err != nil {
			return fail(fmt.Errorf("handshake: %w", err))
		}
		line.text = strings.TrimSpace(line.text)
		if line.text == "uciok" {
			break
		}
		if strings.HasPrefix(line.text, "id name ") {
			e.name = strings.TrimPrefix(line.text, "id name ")
		}
		if strings.HasPrefix(line.text, "option name ") {
			name, _, _ := strings.Cut(strings.TrimPrefix(line.text, "option name "), " type ")
			advertised[name] = true
		}
		if strings.HasPrefix(line.text, "id ") || strings.HasPrefix(line.text, "option ") {
			e.log.Identity = append(e.log.Identity, line.text)
		}
	}
	keys := make([]string, 0, len(options))
	for key := range options {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if !advertised[key] {
			return fail(fmt.Errorf("engine does not advertise %q", key))
		}
		if strings.ContainsAny(key+options[key], "\r\n") {
			return fail(fmt.Errorf("invalid option %q", key))
		}
		if err = e.send(deadline, "setoption name "+key+" value "+options[key]); err != nil {
			return fail(err)
		}
	}
	if err = e.send(deadline, "ucinewgame\nisready"); err != nil {
		return fail(err)
	}
	for {
		line, err := e.nextLine(deadline)
		if err != nil {
			return fail(fmt.Errorf("ready: %w", err))
		}
		if strings.TrimSpace(line.text) == "readyok" {
			return e, processRecord{}, nil
		}
	}
}

func completeUCILine(data []byte, eof bool) (int, []byte, error) {
	if end := bytes.IndexByte(data, '\n'); end >= 0 {
		return end + 1, bytes.TrimSuffix(data[:end], []byte{'\r'}), nil
	}
	if eof && len(data) > 0 {
		return 0, nil, fmt.Errorf("%w: truncated line", errUCIProtocol)
	}
	return 0, nil, nil
}

func (e *engine) readLines() {
	defer close(e.done)
	defer func() {
		e.readEnd = time.Now()
		close(e.lines)
	}()
	scanner := bufio.NewScanner(e.out)
	scanner.Split(completeUCILine)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		at := time.Now()
		raw := scanner.Text()
		line := strings.TrimSpace(raw)
		if line == "" || line == "info" || strings.HasPrefix(line, "info ") || strings.HasPrefix(line, "info\t") {
			continue
		}
		select {
		case e.lines <- uciLine{raw, at}:
		default:
			e.readErr = fmt.Errorf("%w: control output queue exceeded", errUCIProtocol)
			return
		}
	}
	if err := scanner.Err(); err != nil {
		e.readErr = fmt.Errorf("%w: %v", errUCIProtocol, err)
	}
}

// Wait for the only pending write before returning even on a timeout. Killing
// the worker closes its read end and unblocks writes on all supported hosts.
func (e *engine) send(deadline time.Time, commands string) error {
	if time.Until(deadline) <= 0 {
		return errUCIDeadline
	}
	written := make(chan error, 1)
	go func() {
		_, err := fmt.Fprintln(e.writer, commands)
		written <- err
	}()
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	select {
	case err := <-written:
		if err != nil {
			return fmt.Errorf("%w: %v", errUCIExit, err)
		}
		return nil
	case <-timer.C:
		select {
		case err := <-written:
			if err == nil {
				return nil
			}
		default:
			e.kill()
			e.writer.Close()
			<-written
		}
		return errUCIDeadline
	}
}

func (e *engine) nextLine(deadline time.Time) (uciLine, error) {
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	var line uciLine
	var ok bool
	select {
	case line, ok = <-e.lines:
	case <-timer.C:
		select {
		case line, ok = <-e.lines:
		default:
			return uciLine{}, errUCIDeadline
		}
	}
	if !ok {
		if !e.readEnd.Before(deadline) {
			return uciLine{at: e.readEnd}, errUCIDeadline
		}
		if e.readErr != nil {
			return uciLine{at: e.readEnd}, e.readErr
		}
		return uciLine{at: e.readEnd}, errUCIExit
	}
	if !line.at.Before(deadline) {
		return line, errUCIDeadline
	}
	return line, nil
}

type moveReply struct {
	move, raw string
	elapsed   time.Duration
}

func (e *engine) search(history []string, goCommand string, allowance time.Duration) (moveReply, error) {
	position := "position startpos moves " + strings.Join(history, " ")
	started := time.Now()
	deadline := started.Add(allowance)
	if err := e.send(deadline, position+"\n"+goCommand); err != nil {
		return moveReply{elapsed: time.Since(started)}, err
	}
	for {
		line, err := e.nextLine(deadline)
		reply := moveReply{raw: line.text, elapsed: time.Since(started)}
		if !line.at.IsZero() && !line.at.Before(started) {
			reply.elapsed = line.at.Sub(started)
		}
		if err != nil {
			return reply, err
		}
		fields := strings.Fields(line.text)
		if fields[0] != "bestmove" {
			continue
		}
		if line.at.Before(started) {
			return reply, fmt.Errorf("%w: unsolicited bestmove", errUCIProtocol)
		}
		if len(fields) < 2 {
			return reply, fmt.Errorf("%w: bestmove is missing a move", errUCIProtocol)
		}
		if len(fields) != 2 && (len(fields) != 4 || fields[2] != "ponder" || !uciCoordinate(fields[3])) {
			return reply, fmt.Errorf("%w: malformed bestmove", errUCIProtocol)
		}
		if !uciCoordinate(fields[1]) && fields[1] != "(none)" && fields[1] != "0000" {
			return reply, fmt.Errorf("%w: malformed move %q", errUCIProtocol, fields[1])
		}
		reply.move = fields[1]
		return reply, nil
	}
}

func uciCoordinate(s string) bool {
	return (len(s) == 4 || len(s) == 5 && strings.ContainsRune("qrbn", rune(s[4]))) &&
		s[0] >= 'a' && s[0] <= 'h' && s[1] >= '1' && s[1] <= '8' &&
		s[2] >= 'a' && s[2] <= 'h' && s[3] >= '1' && s[3] <= '8'
}

func (e *engine) move(history []string, allowance, grace time.Duration) (string, time.Duration, error) {
	reply, err := e.search(history, fmt.Sprintf("go movetime %d", allowance.Milliseconds()), allowance+grace)
	return reply.move, reply.elapsed, err
}

func (e *engine) kill() {
	if err := e.cmd.Process.Kill(); err == nil {
		e.forceKill = true
	}
}

func (e *engine) close() processRecord {
	if e.closed {
		return e.log
	}
	e.closed = true
	deadline := time.Now().Add(100 * time.Millisecond)
	if !e.forceKill {
		_ = e.send(deadline, "quit")
	}
	e.writer.Close()
	timer := time.NewTimer(time.Until(deadline))
	select {
	case <-e.done:
	case <-timer.C:
		e.kill()
		e.out.Close()
		<-e.done
	}
	timer.Stop()
	// Even a peer that closes its stdout without exiting must be reaped.
	exited := make(chan error, 1)
	go func() { exited <- e.cmd.Wait() }()
	var err error
	timer = time.NewTimer(time.Until(deadline))
	select {
	case err = <-exited:
	case <-timer.C:
		e.kill()
		err = <-exited
	}
	timer.Stop()
	if err != nil {
		e.log.Exit = err.Error()
	} else {
		e.log.Exit = "exit status 0"
	}
	if state := e.cmd.ProcessState; state != nil {
		e.log.CPU = state.UserTime() + state.SystemTime()
	}
	e.log.Stderr = e.stderr.String()
	e.log.Forced = e.forceKill
	return e.log
}
