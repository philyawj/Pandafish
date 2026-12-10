# Stage 6 final qualification protocol

Stage 6 starts at `a5f284a916ccaeef4d48c2fdb815bf398cb56a60`, the
[PR #49](https://github.com/philyawj/Pandafish/pull/49) merge and verified
remote `main`. Its production engine builds byte-identically to the frozen
candidate described in the [Stage 5 identity record](../v2-stage-5/CANDIDATE.md).
All qualification uses that candidate before any release identity change.

| Input | Source | SHA-256 |
| --- | --- | --- |
| RC Darwin ARM64 | `f316477032f50615a445d3f40203fe8b895ebc07` | `20b950cb52a12376799162af1b05242a597d47c69f2cd91304166fa1a068932b` |
| RC Linux ARM64 | Same | `07e36c3fe255b4c1c36704799967da72cafccc39db2486bc864e00c3d5ed521b` |
| Original v1.0 Darwin ARM64 | `27a34937c2aaee23d6e22bf60cee9b0075c16ad6` | `085346c77e8d4e0040a9002e4182714a9ff3cab950b6ed4e88b654ffa01624e3` |
| Qualified runner | `42a03a6da2531107ca3f3cde72e05b3e22733491` | `4b873764d1536963031fc17094fb2afd57c044aacf455d1f1a56e8e1556b4853` |
| Stockfish 19 rules oracle | Stage 2 native pin | `dc2f18c34ae962dff591b66147d220ec06e61d756b93d8a4f5e04fd8e55c251f` |

The frozen RC source tree is `a732e30e42d0a84b366e8bdb8e8e7a993df43fb9`.
Its chess backend tree is `193413bc24472ec97184d05c49efa98117f7dc6b`.
Build each program from its clean source archive using Go 1.25.0 and
`CGO_ENABLED=0 go build -trimpath -buildvcs=false`. Use the native
Darwin ARM64 binary `rc-darwin-arm64` and native reference `v1`.

## Preflight, holdout custody and manifest freeze

Use the qualified Apple M2 on macOS 26.6.2 (25G83), AC, Low Power Mode off,
with space and memory for two slots, no competing chess workload or material
background load, and `caffeinate -i` during execution. Check power, thermals and
process load immediately before dispatch and periodically during play. Stop
affected runners gracefully for verified material infrastructure interference.
Leave unrelated processes and system settings under owner control.
Sample host load every 30 seconds during play. A named competing chess,
Spotlight or media-analysis process at or above 70% of one core triggers
an interruption. Run the dispatcher under `caffeinate -i` to protect
both slots and allow it to signal the affected runner directly.
This paragraph records the original policy for the historical receipts.
Subsequent operations follow the [prospective host amendment](HOST_POLICY.md)
after its development-only validation.

Verify the Stage 2 ciphertext SHA-256
`586da557c45c548d95638102dc5519efbe8f1a63625199872bcf2f8c2eb6c9f1`.
After the binary, host, budget and protocol checks pass, authenticate it in Go
with AES-256-GCM, prefixed nonce, associated data `Pandafish v2 Stage 6 opening schedule`
and the original owner-local key. Verify plaintext SHA-256
`4cf0e7bf668be4d7be3d2c922591744d383a51cc5caea2a04eefd9b05e81c697`.
The key and decrypted inputs stay local. The Go freeze helper shards the
authenticated histories directly without a full plaintext file on disk.
[Original allocation and custody](../../../../docs/STAGE_2.md#opening-allocations-and-final-commitment)

Use all 192 families once. Assign consecutive two-family blocks alternately
to slots 1 and 2, preserving the order within each shard. Use `pair_seed`
for slot 1 and `pair_seed + 1` for slot 2, with the runner's original PCG
order and alternating first color. Both 96-family shards have 48 starts
with each candidate-first color. Freeze complete expected manifests for
both slots before dispatch. The pinned runner has a single initialization
and play command. It writes and seals its journal manifest before each
slot's first start. Verify those journal manifests against the prelaunch
freeze, with the runner's recorded creation timestamps as the only difference.

Run the [Stage 5 handoff commands](../v2-stage-5/RUNBOOK.md#stage-6-handoff-procedure)
with `-base-ms 10000 -inc-ms 100 -rss-ms 500 -starts 240 -game-wall 110s
-wall 3h50m -cpu 4h` per slot and the runner's 600-ply watchdog. Use one
search worker, `GOMAXPROCS=1`, fresh engine processes, the verified default
`Ponder=false`, strict clocks without grace and no books or tablebases.
Use a 25-minute replay watchdog per shard, with the two audits eligible to
run together. Use the unmodified qualified runner for both play and replay.

## Budgets, recovery and decision

Accepted cumulative debit at entry is 10.643386111 aggregate CPU-hours,
6.161747222 occupied benchmark host-hours and 3,658 charged starts. The
Stage 6 ceilings are 12 CPU-hours, 6 host-hours and 1,200 starts, inside
the 58 CPU-hour, 30 host-hour and 5,712-start project ceilings. No unassigned
prior-stage resource transfers apply. The accepted campaign forecast including
recovery is 5.1704 CPU-hours and 2.7468 occupied host-hours.
[Accepted ledger](../v2-stage-5/cumulative-ledger.json) · [Forecast](../v2-stage-5/stage6-forecast.json)

The campaign ceiling is 9 CPU-hours, 4.5 occupied host-hours and 960 charged
starts. The two runner play caps together reserve 8 CPU-hours. A shared
3-hour-50-minute occupied play cap covers both slots, including recovery.
The remaining 1 CPU-hour and 40 host-minutes cover auditing and overhead.
Charge 384 primary launches and 384 independent replays, plus at most 96
replacement launches and 96 corresponding replay charges. Track completed
and superseded attempts, replay starts, outer process CPU and occupied wall
across initial play, interruptions and resumes. Keep the separate mandatory
runtime reserve of 3 CPU-hours, 1.5 host-hours and 240 starts available.

On verified interruption, keep the original manifests, raw journals and all
complete pairs. Retain scored genuine engine faults. Reconcile missing
results only with independent interruption evidence and the runner's
`increment-resolve` procedure. After rechecking readiness and remaining
shared capacity, resume the original interrupted shard with `increment
-resume -dir DIRECTORY`. Count concurrent occupied wall once. A watchdog,
unresolved journal, invalid replay or budget breach blocks qualification.
[Stage 2 recovery and pair analysis](../../../../docs/STAGE_2.md#recovery-and-pair-analysis)

Apply the gate once after 192 pairs, 384 counted games and 384 successful
independent replays. Require no engine faults or forced exits, positive
pre-increment clock margins, complete RSS coverage and peak RSS at most
64 MiB per engine. Pool the five bins across both disjoint shards. Use the
original two-sided 95% exact pair percentile interval with the existing
bounded-mean Hoeffding fallback when fewer than ten pairs lie outside the
modal bin. Require a score of at least 55% and a lower interval endpoint
strictly greater than 50%. Report W/D/L, reliability, clock and resource
records, and the relative logistic Elo transform where finite. Preserve
evidence and stop with a blocked strength gate if these requirements fail.
The holdout remains spent after use. Historical results retain their own
samples and candidate identities.
[Prespecified benchmark analysis](../../../benchmark/README.md#analysis-and-decisions)
