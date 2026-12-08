# Stage 3 controlled continuation

The owner closed foreground apps and force-quit `mds_stores`. macOS
relaunched it and indexing continued. The owner then paused Data volume
indexing at 20:50:50 UTC. The M2 stayed on AC power with Low Power Mode off
and clear thermal status at the sampled boundaries. The fixed profile,
allocation batches, timed diagnostic and alternating warm comparison ran
serially with `GOMAXPROCS=1` and sleep assertions. The original source
exports were moved to local temporary storage with symlinks at their
previous ignored workspace paths.
[Restart sample](host-after-quit.txt) · [Quiet preflight](host-indexing-disabled.txt) ·
[Cold samples](profile/host-cold.txt) · [Timed samples](profile/host-timed.txt) ·
[Warm samples](h1/host-warm.txt)

The initial invocation of `warm-plan` stopped before creating a plan
because its mandatory `--preflight-state` was omitted from the initial
runbook. The existing workflow then rebuilt and byte-compared the H1 engine
and test binary from `db724e2d8991c7dc0a2d783398e195ee7957f25f` and passed
the focused history and independent rules checks. Use its `state.json`
as the argument to `--preflight-state` when generating the warm plan.
The completed [warm plan](h1/warm-plan.json) pins the source, test actors,
historical input and validation state. Absolute paths identify the original
local execution. The archived run state preserves the corresponding digests.
[Validation plan](validation-plan.json) · [Validation receipt](validation.time.txt) ·
[Warm run state](h1/warm/run/state.json)

## Controlled results

The 720-iteration fixed profile completed at 11.701 ms per operation.
Its unprofiled entry median was 11.658 ms, with a 0.36% relative range.
The timed 100 ms diagnostic completed all 1,145 roots and 193,164,020
nodes, with completed depths 4–10 and median search time of 95.001 ms.
In its CPU profile, `stopped` accounted for 28.31% cumulative samples,
`searchMoves` for 24.44%, and `popPosition` for 2.94%. The single main-search
entry stop site accounts for 4.98% of total samples before restricting it
to quiescence transitions. That bounds the opportunity from dropping only
the adjacent duplicate poll and gives no headroom for a new 5% objective.
[Fixed CPU profile](profile/cold-cpu-cumulative.txt) ·
[Timed CPU profile](profile/timed-cpu-cumulative.txt) ·
[Entry stop attribution](profile/timed-searchAtPly.txt) ·
[Timed summary](profile/entry-timed-summary.json)

The cold heap profile attributes 94.24% of sampled allocation bytes to
`newTable`, which the cold harness creates per iteration. The warm fixture
reuses a table within each game. This allocation attribution describes the
cold workload and supplies limited evidence for search-session redesign.
[Cold heap profile](profile/cold-heap-top.txt)

The three H1 warm ratios, in run order, were 0.979455, 0.978975 and 0.979102.
All six batches matched depth five, score, root move and 43,544,460 nodes
across 1,145 roots. The median saving of 2.09% misses the frozen 5% gate.
Cold median elapsed fell from 11.658 to 11.429 ms. Cold median allocation
was 3,340,582 B and 3,477 allocations per operation in both actors. Peak
RSS fell by 344,064 bytes in these cold samples. The Stage 2 engine stays
accepted. No competitive game or added fixture game was started.
[Warm gate](h1/warm/warm-gate.json) · [Numeric gate](h1/exact-gate.json)

Measured debit from this continuation is 260.21 CPU-seconds and 259.38
occupied benchmark host-seconds. Combined with the entry ledger, Stage 3
measured 622.17 CPU-seconds and 323.85 occupied host-seconds. The charged
total is 0.21 CPU-hours, 0.10 host-hours and 120 fixture starts, retaining
the existing allowances and rounding up after this continuation.
[Continuation ledger](ledger.json) · [Entry ledger](../ledger.json)
