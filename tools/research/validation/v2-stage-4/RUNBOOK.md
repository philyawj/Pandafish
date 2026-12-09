# Stage 4 measurement and recovery

Scope and cumulative ceilings follow the [owner prompt](../../../../PROMPTS.md#stage-4--evaluation-improvements).
The [entry](ENTRY.md) contains frozen source, runner and reference identities.
Each trial has a preregistration and its own schedule. The positional probes
reuse the Stage 3 historical trajectories and the `choices` implementation.
The native evaluator benchmark calls the root evaluator on the historical
FENs, and the warm benchmark uses the existing depth-five history harness.

## Controlled host

Check the Stage 2 native M2 profile, AC power, Low Power Mode off, no
thermal warning, no active heavy competing process, and quiet disk/CPU
activity before starts. Preserve host observations during and after the
run. Use `GOMAXPROCS=1` and `caffeinate -i`. Avoid builds or reference
analysis during controlled play and perform the two independent replays
after both slots finish.

The frozen runner is the Stage 2 Go executable rebuilt from
`42a03a6da2531107ca3f3cde72e05b3e22733491`. The separate test harness
uses the runner source's journal reader, interval function and atomic JSON
writer. It compiles in a scratch export at the merge revision. It does
not change the runner executable or its protocol. Copy `match_test.go`
to `tools/benchmark/stage4_match_test.go` in that export and use
`CGO_ENABLED=0 go test -c -trimpath -tags stage4match ./tools/benchmark`.
Build once. Each lane dispatches the two frozen partitions with one runner
per slot. Both use 500 ms RSS sampling, a single engine worker and fresh
processes for each game. Openings follow the preassigned slice and each slot
gets alternating blocks of two input families. The frozen runner determines
pair order and balances first colors within each slot. Positive clock
margins, complete RSS coverage under 64 MiB, independent replay and
absence of engine faults or forced exits are required.

```sh
export GOMAXPROCS=1
export STAGE4_MATCH_PLAN=tools/research/validation/v2-stage-4/h1-screen-plan.json
/usr/bin/time -p caffeinate -i tmp/v2-stage-4/bin/match.test \
  -test.run '^TestStage4Dispatch$' -test.v -test.timeout=40m
```

Maintain the original run root until replay and evidence preservation finish.
For a verified interruption, use the Stage 2 `increment -resume -dir`
procedure against the affected slot and its original manifest. Never
redispatch the plan into a fresh directory to replace unfinished results.
Keep genuine engine faults and reconcile a missing result using evidence
before resuming. Keep both colors of each counted pair in one slot.

After both slots finish, run the already frozen runner's replay once for
each slot. A 5-minute per-slot replay watchdog suffices for the planned
screen. Allow 15 minutes per slot for a confirmation. Use the same
`STAGE4_MATCH_PLAN` when aggregating. Run the decision exactly once after
complete replay.

```sh
tmp/v2-stage-4/bin/runner increment-audit -dir RUN_ROOT/slot-1 \
  -stockfish /opt/homebrew/bin/stockfish \
  -stockfish-sha256 dc2f18c34ae962dff591b66147d220ec06e61d756b93d8a4f5e04fd8e55c251f \
  -wall 5m
tmp/v2-stage-4/bin/match.test -test.run '^TestStage4MatchResult$' -test.v
```

The individual reports are preserved for resource and replay traceability.
The decision pools only the two disjoint slot bins within the frozen primary
sample, using the original Go interval function. Screening and confirmatory
results have separate decisions. No interim interval drives dispatch.
Keep the canonical attempts, available clocks, journals and replay reports.
Charge both runners' CPU and the occupied host interval once. Charge fixtures,
every logged start and each independently replayed game conservatively.

## Evaluation diagnostics

Copy the tagged [probe](probe_test.go) into each scratch engine export as
`stage4_probe_test.go` and build a test binary with
`CGO_ENABLED=0 go test -c -trimpath -tags stage4probe`. Set `STAGE4_COHORT`
to the [historical root record](../v2-stage-3/opportunity/entry.json).
Run `TestStage4Activation` for the phase-band counts. Use
`-test.run '^$' -test.bench '^BenchmarkStage4Static$' -test.benchmem`
and `-test.benchtime=2500000x` for the component batch. Use
`TestResearchWarmWorkload` with `WARM_MODE=search`, `WARM_DEPTH=5`,
separate `WARM_OUTPUT` and the same [historical PGN input](../../../benchmark/research/v0.21-rank-order/screen/v0.21-rank-order-dev-vs-v0.20-and-stockfish-3-and-sacrifice-v0.2.0-b528f0ba)
for every search batch. Keep the alternating parent/candidate,
candidate/parent, parent/candidate order and the original sample sizes.
The frozen Go `warm-report` checks the complete fixed-depth rows and
reports elapsed and node ratios independently. Candidate NPS divided by
parent NPS is node ratio divided by elapsed ratio for each pair.

Run the frozen Go `choices` with the pinned Stockfish, one worker, one
trial, 100 ms per actor and the declared synthetic and historical cases.
Keep actual selections, reported depths, 100,000-node reference outputs
and adverse examples. Use existing `TestCandidateFixedWork` with explicit
`CANDIDATE_INPUT`, `CANDIDATE_OUTPUT` and `CANDIDATE_DEPTH` to compare
completed fixed depths independently from equal-clock choices.
