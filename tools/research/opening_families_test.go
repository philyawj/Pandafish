package main

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpeningFamilyTransposition(t *testing.T) {
	g := newFamilyGraph()
	sequences := []string{
		"g1f3 g8f6 g2g3 g7g6 f1g2",
		"g2g3 g7g6 g1f3 g8f6 b1c3",
		"e2e4 c7c5 g1f3 b8c6 d2d4",
	}
	var ids []string
	for _, s := range sequences {
		game, err := probeGame(probeCase{Position: "position startpos moves " + s})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, g.add(sampleFromGame(game, 5)))
	}
	if ids[0] == ids[1] || g.root(ids[0]) != g.root(ids[1]) || g.root(ids[1]) == g.root(ids[2]) {
		t.Fatalf("unexpected family relationship: %q", ids)
	}
}

func TestSealSyntheticOpeningSchedule(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "key")
	var unused []string
	for i := range 240 {
		unused = append(unused, fmt.Sprintf("fixture-%d", i))
	}
	var checked []string
	commitment, err := sealOpeningHoldout(dir, keyPath, unused, func(openings []string) error {
		checked = openings
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	key, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "final-schedule.sealed")
	sealed, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(sealed), "fixture-") || hash(sealed).SHA != commitment.SealedSHA {
		t.Fatalf("sealed fixture evidence differs: %v", err)
	}
	data, err := aead.Open(nil, nil, sealed, []byte("Pandafish v2 Stage 6 opening schedule"))
	if err != nil || hash(data).SHA != commitment.PlainSHA {
		t.Fatalf("commitment differs: %v", err)
	}
	var schedule struct{ Openings []string }
	if err := json.Unmarshal(data, &schedule); err != nil || len(schedule.Openings) != 192 {
		t.Fatalf("invalid sealed fixture length: %d, %v", len(schedule.Openings), err)
	}
	seen := make(map[string]bool)
	for i, opening := range schedule.Openings {
		if opening != checked[i] || seen[opening] {
			t.Fatalf("sealed fixture duplicates or changes a validated opening")
		}
		seen[opening] = true
	}
}
