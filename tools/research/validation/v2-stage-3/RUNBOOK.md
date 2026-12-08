# Stage 3 controlled measurement runbook

Use the [entry plan](ENTRY_PLAN.md) and [frozen H1 criteria](H1_PLAN.md).
Start only after a fresh M2 preflight confirms AC power, Low Power Mode
off, clear thermal status and an idle host. Recheck at batch boundaries
and log competing processes if a workload appears. Use `GOMAXPROCS=1`,
one engine worker, no simultaneous validation builds or other chess work,
and a macOS idle sleep assertion for the measured batches.

The following commands assume the binaries and evidence are at the paths
recorded in the [Stage 3 handoff](../../../../docs/STAGE_3.md). Use new run
directories for verified recovery from contamination. Preserve any prior
partial records and charge their resource use.

```sh
stage3=tmp/v2-stage-3
evidence=tools/research/validation/v2-stage-3
export GOMAXPROCS=1 CANDIDATE_INPUT="$evidence/entry-positions.json"
mkdir -p "$evidence/profile" "$evidence/h1/warm"
/usr/bin/time -lp caffeinate -i "$stage3/bin/entry.test" -test.run='^$' \
  -test.bench='^BenchmarkCandidateProfile$' -test.benchtime=720x -test.benchmem \
  -test.timeout=90s -test.cpuprofile="$evidence/profile/entry-cpu.prof" \
  -test.memprofile="$evidence/profile/entry-heap.prof" > "$evidence/profile/entry-profile.txt" 2>&1
```

Check the command result and the host. Run the same benchmark with
`-test.benchtime=360x` and without either profile flag in each of three
entry batches. Save `/usr/bin/time -lp` output and `-test.benchmem` for
each as `profile/entry-1.txt` through `profile/entry-3.txt`. Use `go tool
pprof -top` to report sampled leaf and cumulative CPU time. For a timed
baseline diagnostic, run `TestResearchWarmWorkload` with `WARM_DEPTH`
unset, a separate output path, the same historical `WARM_INPUT` below,
`WARM_MODE=search`, `-test.timeout=3m` and a separate CPU profile. Retain
completed depth and nodes as descriptive observations under the existing
100 ms movetime request. Use the fixed-work records for exact-work gates.

Run the three H1 cold allocation batches with `h1.test`, the same
360-iteration command and `h1/cold-1.txt` through `h1/cold-3.txt`.
The earlier cold signature result is independent of these timing batches.
Run the warm gate from the H1 source commit with the rebuilt Go research
tool and the existing historical trajectory. The Go workflow pins its
source and input digests and alternates the six test processes.

```sh
warm_input=tools/benchmark/research/v0.21-rank-order/screen/v0.21-rank-order-dev-vs-v0.20-and-stockfish-3-and-sacrifice-v0.2.0-b528f0ba
"$stage3/bin/research" warm-plan \
  --baseline-test "$stage3/bin/entry.test" --candidate-test "$stage3/bin/h1.test" \
  --input "$warm_input" --evidence "$evidence/h1/warm" \
  --out "$evidence/h1/warm-plan.json" --roots 1145 --depth 5 --exact \
  --max-node-ratio 1 --max-time-ratio 0.95
/usr/bin/time -p caffeinate -i "$stage3/bin/research" workflow \
  --plan "$evidence/h1/warm-plan.json" --out "$evidence/h1/warm/run" \
  > "$evidence/h1/warm.time.txt" 2>&1
```

The numeric H1 gate reads the report even if the 5% workflow gate fails.
An earlier workflow stop retains the failed or incomplete batch records.
Review quiet-host samples along with the numeric gate, the baseline noise,
allocation results and RSS. RSS comes from the same fixed-iteration cold
processes. Resolve any inconclusive measurements before promotion.

```sh
go run "$evidence/exact_gate.go" -dir "$evidence" > "$evidence/h1/exact-gate.json"
```
