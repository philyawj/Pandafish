//go:build !darwin && !linux

package main

import (
	"fmt"
	"os"
	"time"
)

func lockRun(string) (*os.File, error) {
	return nil, fmt.Errorf("increment run locking is supported on macOS and Linux")
}

func runnerCPU() (time.Duration, error) {
	return 0, fmt.Errorf("increment CPU accounting is supported on macOS and Linux")
}
