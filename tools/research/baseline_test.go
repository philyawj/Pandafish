package main

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

// TestNativeBaseline captures stable UCI fields without timing or NPS.
func TestNativeBaseline(t *testing.T) {
	testNativeBaseline(t, nativeParityOptions{})
}

func TestNativePonderOrdinaryParity(t *testing.T) {
	if os.Getenv("PANDAFISH_STAGE5_PARITY") != "1" {
		t.Skip("set PANDAFISH_STAGE5_PARITY for H5 versus pondering integration")
	}
	testNativeBaseline(t, nativeParityOptions{candidateName: "Pandafish v2.0-rc1", candidateAddsPonder: true})
}

func TestNativeReleaseVersionParity(t *testing.T) {
	if os.Getenv("PANDAFISH_RELEASE_PARITY") != "1" {
		t.Skip("set PANDAFISH_RELEASE_PARITY for the version-only release comparison")
	}
	testNativeBaseline(t, nativeParityOptions{baselineName: "Pandafish v2.0-rc1", candidateName: "Pandafish v2.0"})
}

func TestNativeDeploymentRuntimeParity(t *testing.T) {
	profile := os.Getenv("PANDAFISH_DEPLOYMENT_PARITY")
	if profile == "" {
		t.Skip("set PANDAFISH_DEPLOYMENT_PARITY for fixed-work deployment comparison")
	}
	if profile != "default" && profile != "2" {
		t.Fatalf("unknown deployment runtime profile %q", profile)
	}
	testNativeBaseline(t, nativeParityOptions{baselineName: "Pandafish v2.0-rc1", candidateName: "Pandafish v2.0-rc1", runtimeProfile: profile})
}

type nativeParityOptions struct {
	baselineName, candidateName string
	candidateAddsPonder         bool
	runtimeProfile              string
}

func testNativeBaseline(t *testing.T, options nativeParityOptions) {
	t.Helper()
	base, candidate := os.Getenv("PANDAFISH_BASELINE"), os.Getenv("PANDAFISH_COMPARE")
	if base == "" || candidate == "" {
		t.Skip("set PANDAFISH_BASELINE and PANDAFISH_COMPARE")
	}
	type request struct{ Position, Go string }
	type signature struct {
		Request request
		Move    string
		Score   probeScore
	}
	requests := []request{
		{"position startpos", "go depth 4"},
		{"position startpos moves e2e4 c7c5 g1f3 d7d6", "go depth 4"},
		{"position startpos moves g1f3 g8f6 f3g1 f6g8 g1f3 g8f6 f3g1", "go depth 4"},
		{"position fen r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", "go depth 3"},
		{"position fen 4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1", "go depth 4 searchmoves e5d6"},
		{"position fen 7k/5Q2/6K1/8/8/8/8/8 b - - 0 1", "go depth 4"},
		{"position fen 7k/6Q1/6K1/8/8/8/8/8 b - - 0 1", "go depth 4"},
	}
	name := ""
	var transcript []string
	compare := func(path string, candidate bool) []signature {
		t.Helper()
		if options.runtimeProfile != "" {
			t.Setenv("GOMAXPROCS", "1")
			if candidate && options.runtimeProfile == "default" {
				if err := os.Unsetenv("GOMAXPROCS"); err != nil {
					t.Fatal(err)
				}
			} else if candidate {
				t.Setenv("GOMAXPROCS", options.runtimeProfile)
			}
		}
		e, err := startEngine(path, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer e.close()
		if name == "" {
			name = e.name
		}
		wantName := options.baselineName
		if candidate && options.candidateName != "" {
			wantName = options.candidateName
		}
		if wantName == "" {
			wantName = name
		}
		if wantName != e.name {
			t.Fatalf("UCI name got %q want %q", e.name, wantName)
		}
		send := func(line string) {
			if err := e.send(line); err != nil {
				t.Fatal(err)
			}
		}
		read := func() string {
			select {
			case line, ok := <-e.lines:
				if !ok {
					t.Fatal("engine closed its UCI output")
				}
				return line
			case <-time.After(3 * time.Second):
				t.Fatal("UCI transcript stalled")
				return ""
			}
		}
		send("uci")
		var wire []string
		foundPonderOption := false
		for {
			line := read()
			if line == "option name Ponder type check default false" {
				foundPonderOption = true
				if candidate && options.candidateAddsPonder {
					continue
				}
			}
			if candidate && options.candidateName != "" && strings.HasPrefix(line, "id name ") {
				line = "id name " + name
			}
			wire = append(wire, line)
			if line == "uciok" {
				break
			}
		}
		if (options.baselineName != "" || candidate && options.candidateAddsPonder) && !foundPonderOption {
			t.Fatal("missing default-disabled Ponder option")
		}
		send("position startpos")
		send("go ponder depth 1 searchmoves e2e4")
		send("isready")
		if line := read(); line != "readyok" {
			t.Fatalf("legacy ponder idle reply: %s", line)
		}
		wire = append(wire, "readyok")
		send("ponderhit")
		for {
			if line := read(); !strings.HasPrefix(line, "info ") {
				wire = append(wire, line)
				break
			}
		}
		if wire[len(wire)-1] != "bestmove e2e4" {
			t.Fatalf("legacy ponder hit reply: %v", wire)
		}
		send("stop")
		send("isready")
		if line := read(); line != "readyok" {
			t.Fatalf("legacy ponder stop emitted duplicate: %s", line)
		}
		wire = append(wire, "readyok")
		if transcript == nil {
			transcript = wire
		} else if !reflect.DeepEqual(transcript, wire) {
			t.Fatalf("UCI transcript differs: %q vs %q", wire, transcript)
		}
		var signatures []signature
		for _, req := range requests {
			for _, line := range []string{"ucinewgame", "isready"} {
				if err := e.send(line); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := e.wait("readyok", 2*time.Second); err != nil {
				t.Fatal(err)
			}
			q := e.probe(req.Position, req.Go, 4*time.Second)
			if q.Error != "" || q.Move == "" {
				t.Fatalf("%+v", q)
			}
			if q.Move != "0000" && (q.Score.Depth == 0 || q.Score.Nodes == 0 ||
				len(q.Score.PV) == 0 || q.Score.PV[0] != q.Move) {
				t.Fatalf("missing search signature: %+v", q)
			}
			signatures = append(signatures, signature{req, q.Move, q.Score})
		}
		return signatures
	}
	want, got := compare(base, false), compare(candidate, true)
	if !reflect.DeepEqual(want, got) {
		t.Errorf("signatures differ:\nreference %+v\ncomparison %+v", want, got)
	}
	if out := os.Getenv("PANDAFISH_SIGNATURES"); out != "" {
		receipt := map[string]any{"uci_name": name, "transcript": transcript, "signatures": want, "match": reflect.DeepEqual(want, got)}
		if options.baselineName != "" {
			receipt["compared_uci_name"] = options.candidateName
		}
		if options.runtimeProfile != "" {
			receipt["baseline_gomaxprocs"], receipt["compared_gomaxprocs"] = "1", options.runtimeProfile
		}
		data, err := json.MarshalIndent(receipt, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(out, append(data, '\n'), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReleaseSourceManifest(t *testing.T) {
	root, path := os.Getenv("PANDAFISH_RELEASE_SOURCE"), os.Getenv("PANDAFISH_RELEASE_MANIFEST")
	if root == "" || path == "" {
		t.Skip("set PANDAFISH_RELEASE_SOURCE and PANDAFISH_RELEASE_MANIFEST")
	}
	var m struct {
		Sources  map[string]string `json:"source_sha256"`
		Licenses map[string]string `json:"license_sha256"`
	}
	if err := load(path, &m); err != nil {
		t.Fatal(err)
	}
	if len(m.Sources) == 0 || len(m.Licenses) != 2 {
		t.Fatal("missing manifest identities")
	}
	for name, want := range m.Sources {
		got, err := probeDigest(root + "/" + name)
		if err != nil || got != want {
			t.Errorf("%s SHA-256 got %s error %v", name, got, err)
		}
	}
	for name, want := range m.Licenses {
		got, err := probeDigest(root + "/" + name)
		if err != nil || got != want {
			t.Errorf("%s SHA-256 got %s error %v", name, got, err)
		}
	}
	t.Logf("verified %d source hashes and %d license hashes", len(m.Sources), len(m.Licenses))
}
