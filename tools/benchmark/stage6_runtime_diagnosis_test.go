//go:build stage6qualification

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/philyawj/Pandafish/internal/telemetry"
)

type stage6RuntimeCell struct {
	Profile   string
	Effective int
	Traced    bool
	Pings     []time.Duration
	Stops     []stage6StopSample
	PingP99   time.Duration
	StopP99   time.Duration
}

type stage6StopSample struct {
	Elapsed, ToHandler, ToBestmove, ToReader time.Duration
}

func stage6SetRuntime(t *testing.T, profile string) {
	t.Helper()
	t.Setenv("GOMAXPROCS", profile)
	if profile == "default" {
		if err := os.Unsetenv("GOMAXPROCS"); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStage6RuntimeSchedulingMatrix(t *testing.T) {
	root := stage6Root(t)
	engine := requirePonderBinary(t)
	stage6RequireDigest(t, engine, stage6RCSHA)
	dir := filepath.Join(root, "runtime-matrix")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	host, err := os.Create(filepath.Join(dir, "host.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close()
	if err := stage6Preflight(host, true); err != nil {
		t.Fatal(err)
	}
	var guard stage6HostGuard
	var cells []stage6RuntimeCell
	effective := map[string]int{}
	for _, traced := range []bool{false, true} {
		profiles := []string{"1", "2", "default"}
		if traced {
			slices.Reverse(profiles)
		}
		for _, profile := range profiles {
			stage6SetRuntime(t, profile)
			t.Setenv(telemetry.Environment, "")
			if !traced {
				t.Setenv("GODEBUG", "scheddetail=1,schedtrace=120000")
				probe, err := startEngine(engine, nil)
				if err != nil {
					t.Fatal(err)
				}
				p := probe.close()
				if p.Forced || p.Exit != "exit status 0" {
					t.Fatalf("scheduler handshake exit: %+v", p)
				}
				_, field, found := strings.Cut(p.Stderr, " gomaxprocs=")
				n, err := strconv.Atoi(strings.SplitN(field, " ", 2)[0])
				if !found || err != nil || n == 0 {
					t.Fatalf("cannot observe effective GOMAXPROCS: %v", err)
				}
				effective[profile] = n
				if err := os.WriteFile(filepath.Join(dir, profile+"-startup.txt"), []byte(p.Stderr), 0600); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("GODEBUG", "")
			cell := stage6RuntimeProbe(t, dir, engine, profile, effective[profile], traced)
			cells = append(cells, cell)
			if err := guard.sample(host, true, stage6Observation{wake: cell.PingP99}); err != nil {
				t.Fatal(err)
			}
			t.Logf("profile=%s effective=%d trace=%t ping p99=%v stop p99=%v", profile, cell.Effective, traced, cell.PingP99, cell.StopP99)
		}
	}
	if err := writeRunJSON(filepath.Join(dir, "matrix.json"), cells); err != nil {
		t.Fatal(err)
	}
}

func stage6RuntimeProbe(t *testing.T, dir, binary, profile string, effective int, traced bool) stage6RuntimeCell {
	t.Helper()
	var trace string
	if traced {
		trace = filepath.Join(dir, "wire-"+profile)
		t.Setenv(telemetry.Environment, trace)
	}
	e, err := startEngine(binary, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer checkPonderExit(t, e)
	if e.name != "Pandafish v2.0-rc1" {
		t.Fatal("unexpected engine identity")
	}
	var wire string
	if traced {
		files, err := filepath.Glob(filepath.Join(trace, fmt.Sprintf("engine-%d-*.jsonl", e.cmd.Process.Pid)))
		if err != nil || len(files) != 1 {
			t.Fatalf("expected one native trace: %v", err)
		}
		wire = files[0]
	}
	cell := stage6RuntimeCell{Profile: profile, Effective: effective, Traced: traced}
	for range 8 {
		sendPonderFixture(t, e, "ucinewgame\nposition startpos\ngo infinite searchmoves e2e4")
		start := time.Now()
		for n := 1; n <= 5; n++ {
			time.Sleep(time.Until(start.Add(time.Duration(n) * 400 * time.Millisecond)))
			at := time.Now()
			sendPonderFixture(t, e, "isready")
			cell.Pings = append(cell.Pings, readSoakResponse(t, e, "readyok").at.Sub(at))
		}
		at := time.Now()
		sendPonderFixture(t, e, "stop")
		response := readSoakResponse(t, e, "bestmove e2e4")
		s := stage6StopSample{Elapsed: response.at.Sub(at)}
		if traced {
			capture := readSoakWire(t, wire, "stop")
			s.ToHandler, s.ToBestmove, s.ToReader = capture.in.Sub(at), capture.out.Sub(capture.in), response.at.Sub(capture.out)
		}
		cell.Stops = append(cell.Stops, s)
		sendPonderFixture(t, e, "isready")
		readSoakResponse(t, e, "readyok")
	}
	pings := slices.Clone(cell.Pings)
	var stops []time.Duration
	for _, stop := range cell.Stops {
		stops = append(stops, stop.Elapsed)
	}
	slices.Sort(pings)
	slices.Sort(stops)
	cell.PingP99, cell.StopP99 = durationQuantile(pings, .99), durationQuantile(stops, .99)
	return cell
}
