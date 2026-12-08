//go:build ignore

// Run two independent, bounded shards of one frozen Stage 2 identity pilot.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type sourceManifest struct {
	Seed    uint64 `json:"schedule_seed"`
	Profile struct {
		BaseMS      int64 `json:"base_ms"`
		IncrementMS int64 `json:"increment_ms"`
		MaxPlies    int   `json:"watchdog_plies"`
		RSSMS       int   `json:"rss_sample_ms"`
	} `json:"clock"`
	Limits struct {
		Game time.Duration `json:"game_watchdog_ns"`
	} `json:"limits"`
	Schedule []struct {
		ID      int      `json:"id"`
		Opening []string `json:"opening"`
	} `json:"schedule"`
}

type slot struct {
	SourceIDs []int    `json:"source_pair_ids"`
	Argv      []string `json:"argv"`
}

func main() {
	root := flag.String("root", "", "Stage 2 scratch root")
	parent := flag.String("parent", "", "Name of original complete single-slot pilot directory")
	lane := flag.String("lane", "", "New two-slot pilot prefix")
	flag.Parse()
	if err := run(*root, *parent, *lane); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(root, parent, lane string) error {
	if root == "" || !(parent == "pilot-screen" && lane == "two-screen" ||
		parent == "pilot-confirm" && lane == "two-confirm") {
		return fmt.Errorf("expected one frozen Stage 2 pilot and its matching new two-slot lane")
	}
	data, err := os.ReadFile(filepath.Join(root, parent, "manifest.json"))
	if err != nil {
		return err
	}
	var source sourceManifest
	if err := json.Unmarshal(data, &source); err != nil {
		return err
	}
	if len(source.Schedule) != 8 || source.Limits.Game <= 0 || source.Profile.RSSMS != 500 {
		return fmt.Errorf("expected the frozen eight-family pilot manifest")
	}
	d := filepath.Join(root, "qualification")
	runner := filepath.Join(root, "pandafish-benchmark")
	engine := filepath.Join(root, "pandafish-stage2")
	revision := "ffc5a15bbb8f492d94a19d64c29542397d2cec81"
	var plans [2]slot
	var commands [2]*exec.Cmd
	var logs [2]*os.File
	defer func() {
		for _, log := range logs {
			if log != nil {
				log.Close()
			}
		}
	}()
	for i := range 2 {
		name := lane + "-slot-" + strconv.Itoa(i+1)
		input := filepath.Join(d, name+".txt")
		var lines []string
		for j, pair := range source.Schedule {
			if j/2%2 == i {
				plans[i].SourceIDs = append(plans[i].SourceIDs, pair.ID)
				lines = append(lines, strings.Join(pair.Opening, " "))
			}
		}
		if err := writeNew(input, []byte(strings.Join(lines, "\n")+"\n")); err != nil {
			return err
		}
		profile := source.Profile
		wall := 8*(source.Limits.Game+time.Second) + time.Minute
		args := []string{runner, "increment", "-dir", filepath.Join(root, name), "-candidate", engine, "-reference", engine,
			"-candidate-revision", revision, "-reference-revision", revision,
			"-openings", input, "-seed", strconv.FormatUint(source.Seed+100+uint64(i), 10),
			"-base-ms", fmt.Sprint(profile.BaseMS), "-inc-ms", fmt.Sprint(profile.IncrementMS),
			"-watchdog-plies", fmt.Sprint(profile.MaxPlies), "-rss-ms", fmt.Sprint(profile.RSSMS),
			"-starts", "8", "-game-wall", source.Limits.Game.String(), "-wall", wall.String(), "-cpu", (3 * wall).String(),
			"-host", fmt.Sprintf("Apple M2 macOS 26.6.2 AC, two slots, slot %d of 2", i+1)}
		plans[i].Argv = args
		logs[i], err = os.OpenFile(filepath.Join(d, name+".time"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		commands[i] = exec.Command("/usr/bin/time", append([]string{"-p"}, args...)...)
		commands[i].Stdout, commands[i].Stderr = logs[i], logs[i]
	}
	record, err := json.MarshalIndent(map[string]any{
		"source_manifest_sha256": fmt.Sprintf("%x", sha256.Sum256(data)),
		"prepared_utc":           time.Now().UTC(), "slots": plans,
	}, "", "  ")
	if err != nil {
		return err
	}
	if err := writeNew(filepath.Join(d, lane+"-dispatch.json"), append(record, '\n')); err != nil {
		return err
	}
	if err := commands[0].Start(); err != nil {
		return err
	}
	if err := commands[1].Start(); err != nil {
		return errors.Join(err, commands[0].Wait())
	}
	return errors.Join(commands[0].Wait(), commands[1].Wait())
}

func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}
