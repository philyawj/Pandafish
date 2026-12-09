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
