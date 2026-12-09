# Stage 4B reproducibility and recovery

Use the frozen native runner and Stockfish pin recorded at [entry](ENTRY.md).
Run one two-slot sample at a time on qualified M2 AC with Low Power Mode
off and no heavy competing workload. Preflight on each match and profile,
recording power, thermal state and top CPU users. Start no builds or
other engine analysis during controlled play.

Use an accessible Go build cache for clean exports and fixtures. The first
v1.0 rebuild encountered the protected default cache and completed after
selecting the existing workspace cache. The first H1 archive invocation
selected the Stage 4 dispatcher binary, which lacked the archival test.
The Stage 4 archival binary then copied the same independently replayed
sample. No game was repeated to repair the archive.

The original Stage 4 dispatcher implements alternating two-family
shards, two simultaneous runners and the runner's frozen schedule.
Its aggregation helper verifies both replay reports and computes the
same fixed-sample interval used by the production gate. The historical
`Advance` field in those records retains its original rule. Apply
the [Stage 4B protocol](PLAN.md) to the archived statistics and reliability
fields. The runner's manifests contain exact engine and opening identities.
Build the original dispatcher and archive helper with the
[Stage 4 commands](../v2-stage-4/RUNBOOK.md).

For the Stage 4B-only 96-pair comparison and the longer development
sample, apply [the lane patch](match.patch) to a scratch copy of the
original `stage4_match_test.go` using `patch -F 0 -p1`. Compile the
same tagged test package with `go test -c -trimpath -tags stage4match
-overlay OVERLAY.json ./tools/benchmark`. The Go overlay's `Replace`
entry maps the absolute `tools/benchmark/stage4_match_test.go` path to
the patched scratch copy. This patch changes plan lengths, clock/sample
validation and the decision field. Dispatch, replay, archival and pair
statistics keep their existing code. The qualified playing runner is a
separate, unchanged executable.

Use the per-trial JSON as `STAGE4_MATCH_PLAN`. Set `GOMAXPROCS=1` and
launch the dispatch via `caffeinate -i` under an aggregate timer. After
both slots finish, independently replay each with `increment-audit`
using the pinned Stockfish binary. Apply the pair aggregation once.
Archive the chronological journal, canonical results containing PGNs
and clocks, replay reports, receipts and public manifests. The raw local
journals under `tmp/v2-stage-4b` retain the identical move trace stream,
binary snapshots and exact unredacted manifest bytes. The committed
result contains the clock-turn records, so the canonical replay inputs
can be checked independently of the local copies. Hash and inventory
closed evidence once.

After any interruption, verify the host condition and the durable
start/replay ledger. Resume the same slot directory using only
`increment -resume -dir DIRECTORY` and the original qualified runner.
Keep original fault and recovery observations. Use a new pair sample
only if the prospective protocol authorizes a new claim. Track consumed
opening families before moving to another trial.
