# Stage 5 runbook

Start from the [entry identities](ENTRY.md) and [prospective protocol](PLAN.md).
The engine builds are Go 1.25.0, CGO disabled, with `-trimpath
-buildvcs=false`. Keep the qualified runner executable from the Stage 2
source pin. Stockfish 19 independently checks legality and replay at SHA-256
`dc2f18c34ae962dff591b66147d220ec06e61d756b93d8a4f5e04fd8e55c251f`.

## Feature safety

Run `TestPonder` in the root module under normal and race builds. With
the Stockfish path and digest in `PANDAFISH_STOCKFISH` and
`PANDAFISH_STOCKFISH_SHA256`, include the independent prediction checks.
Run `TestNativePonderOrdinaryParity` in `./tools/research` with
`PANDAFISH_STAGE5_PARITY=1` and the H5 and candidate binaries in
`PANDAFISH_BASELINE` and `PANDAFISH_COMPARE`. Run the historical
warm workload with the same roots and depth for both binaries and
aggregate using `warm-report --pairs 3 --exact --max-time-ratio 1.05
--max-node-ratio 1`. The UCI check covers real command handling.
The warm check compares the ordinary search kernel and excludes protocol
and recording cost.

For timing, compile `./tools/benchmark` with `go test -c -trimpath`.
Run `TestPonderNativeLatency`, `TestPonderNativeResourceUse` and
`TestPonderNativeClocks` with `GOMAXPROCS=1` and
`PANDAFISH_PONDER_BIN` pointing to the exact candidate. Check AC,
Low Power Mode, thermals and process load before and during timed runs.
Capture clock wire evidence using `PANDAFISH_TRACE_DIR`. Measure latency
both with tracing off and with tracing on. The optional competitor is
a second instance running `go infinite` with one logical Go processor.
Latency includes client writes and reads, engine scheduling and IPC.

The external client fixture runs the unmodified lichess-bot source
export at `baa2b7e78320b99125a91c2b1805bb7a5c4fb6ea` using Python
3.12.4 with chess 1.11.2. Give `TestActualClientPonder` in
`./tools/lichess` absolute paths in `PANDAFISH_FIXTURE_PYTHON`,
`PANDAFISH_FIXTURE_CLIENT`, `PANDAFISH_PONDER_BIN` and
`PANDAFISH_FIXTURE_EVIDENCE`, plus the pinned Stockfish variables.
The isolated process uses an empty token, a Go loopback service and
an allowlisted environment. The default client control uses the
Pandafish example's disabled setting. Preserve the game wire logs,
clean shutdown and independent legality verdict with the exact
dependency versions. No production settings or credentials are opened.

## Competitive play and recovery

Use the [Stage 4B dispatcher and archive procedure](../v2-stage-4b/RUNBOOK.md).
It accepts both 32-pair screen profiles and 128-pair 10+0.1
confirmation. Use the fixed plan in `STAGE4_MATCH_PLAN` and the
qualified runner at `tmp/v2-stage-5/bin/qualified-runner`.
The existing Go dispatcher starts two color-balanced family shards.
Run one sample at a time under AC with tracing off, `GOMAXPROCS=1`
and `caffeinate -i`. No profiling, builds or competing game jobs
overlap controlled play. Use the same schedule and start budgets on
recovery, with host checks and a new receipt for each resume. Preserve
attempts from superseded pairs and independently replay counted games.

After both slots complete, run `increment-audit` on each slot with
Stockfish. Use `TestStage4MatchResult` to pool the two journals once
and `TestStage4Archive` to retain the source manifests, chronological
starts, canonical game/clock results, and replay files. Apply the
Stage 5 decision rule to the measured score and intervals. The helper's
`Advance` field applies its earlier Stage 4B screen logic to 32 pairs.

Use the separately allocated 32-family integrated comparison only
after selecting the accepted playing configuration. Keep every sealed
Stage 6 family excluded and preserve the commitment.

## Stage 6 handoff procedure

After Stage 5 owner review, merge and separate Stage 6 authorization,
verify the exact release candidate, the original v1.0 reference and the
qualified runner against their source and native binary digests. The
production source is the recorded candidate commit. Later evidence-only
commits can carry handoff and publication records.

Recheck the ciphertext commitment and reserve budget before the owner
provides controlled access to the key. The fixed final comparison is
192 reversed-color families, 384 games at 10+0.1, against original
v1.0 with pondering disabled. Assign balanced 96-family shards before
launch and freeze both runner manifests. Follow the original recovery
procedure against the same manifests. Complete all games and run
independent `increment-audit` for each shard with the pinned oracle.
Compute one interval from the pooled five pair bins. The gate requires
at least 55% observed score, a two-sided paired 95% lower bound above
50%, and all predefined reliability checks.

After authorization and schedule freeze, use these invocations for
each already assigned slot. Supply the exact frozen source hashes,
shard path and seed, and slot ceilings from the campaign plan.

```sh
GOMAXPROCS=1 caffeinate -i "$qualified_runner" increment \
  -dir "$slot_directory" -openings "$frozen_slot_openings" -seed "$frozen_slot_seed" \
  -candidate "$release_candidate" -candidate-revision "$release_candidate_commit" \
  -reference "$original_v1" -reference-revision 27a34937c2aaee23d6e22bf60cee9b0075c16ad6 \
  -base-ms 10000 -inc-ms 100 -rss-ms 500 -starts 240 -game-wall 110s \
  -wall "$slot_play_wall_limit" -cpu "$slot_cpu_limit" -host "$frozen_host_description"

"$qualified_runner" increment -resume -dir "$slot_directory"

"$qualified_runner" increment-audit -dir "$slot_directory" \
  -stockfish "$pinned_stockfish" \
  -stockfish-sha256 dc2f18c34ae962dff591b66147d220ec06e61d756b93d8a4f5e04fd8e55c251f \
  -wall "$slot_audit_wall_limit"
```

Use the resume invocation only for an interrupted shard. Carry the
existing Stage 4B aggregation and archival logic forward with the
authorized 192-pair sample size. The qualified runner stays frozen.
Allocate occupied play plus replay time inside the campaign ceiling.

Budget 384 primary launches plus 384 independent replays. Retain up
to 96 replacement starts and a conservative replay allowance for those
attempts within the 960-start campaign reservation. The remaining 240
charged starts are for mandatory runtime and fixture checks. Check the
measured integrated projection before dispatch alongside the full
Stage 6 reservation of 12 aggregate CPU-hours and 6 benchmark host-hours.
The campaign uses at most 9 CPU-hours and 4.5 host-hours of that reserve.

Run the required both-module, practical-clock, offline-client and
sustained 30-minute native M2 qualification. The Stage 5 six-target
builds establish cross-build coverage. Native Raspberry Pi and
other-host runtime require separately authorized hardware and checks.
Follow the release workflow after final qualification and owner review.
[Stage 6 gate](../../../../PANDAFISH_V2_ROADMAP.md#6-release-qualification-packaging-and-review)
· [Opening and key custody](../../../../docs/STAGE_2.md#opening-allocations-and-final-commitment)

## Reproduce Stage 5 accounting

Run the existing Stage 4 Go ledger over the Stage 5 evidence directory.
Supply 144 conservative fixture starts and 240 CPU-seconds for
untimed build, validation and evidence work. Derive the host allowance
with `go run resume_wall.go -dir STAGE_5_EVIDENCE -other-seconds 240`.
The 240 host-seconds cover initial and client measurements outside the
runner receipt naming. The two resume windows add 2,318 seconds
after rounding upward. Pass the resulting 2,558 seconds as
`-host-allowance`. The project total combines Stage 5 with the
closed Stage 2, 3, 4 and 4B ledgers.
[Stage 4 ledger tool](../v2-stage-4/ledger.go)
· [Stage 5 ledger](ledger.json) · [Cumulative ledger](cumulative-ledger.json)
