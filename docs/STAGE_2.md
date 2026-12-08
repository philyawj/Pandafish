# Pandafish v2 Stage 2 handoff

**Gate status: incomplete pending controlled M2 qualification.** The MacBook
Air Apple M2 host was on AC power with concurrent Pandamizu and Fishtest work
during the host check. Native functional tests and source audits may run in
that environment. Competitive clock, throughput and RSS qualification require
an exclusive window.

The Stage 2 branch is `development/v2-stage-2`, rooted at
`b4cd8fd5fe733df5491446079623c015e08a9f10` (merged PR #44).
The owner controls the Stage 2 review and merge. Stage 3 requires fresh
authorization after this gate passes. [Exact prompt](../PROMPTS.md) ·
[Evidence ledger](../tools/research/validation/v2-stage-2/README.md)

## Build identities and validation

Build the independent v1.0 reference on M2 with Go 1.25.0.

```sh
mkdir -p tmp/v2-stage-2/v1-source
git archive v1.0 | tar -x -C tmp/v2-stage-2/v1-source
CGO_ENABLED=0 go -C tmp/v2-stage-2/v1-source build -trimpath -buildvcs=false -o ../pandafish-v1.0-rebuild .
shasum -a 256 tmp/v2-stage-2/pandafish-v1.0-rebuild
```

The tagged source is `27a34937c2aaee23d6e22bf60cee9b0075c16ad6`.
The rebuilt binary SHA-256 is
`085346c77e8d4e0040a9002e4182714a9ff3cab950b6ed4e88b654ffa01624e3`.
It matches the downloaded release archive's executable, and the tagged
source and licenses verified against its build manifest.
[Published v1.0 assets](https://github.com/philyawj/Pandafish/releases/tag/v1.0)

From the Stage 2 branch checkout, keep its executable separate.

```sh
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o tmp/v2-stage-2/pandafish-stage2 .
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o tmp/v2-stage-2/pandafish-benchmark ./tools/benchmark
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o tmp/v2-stage-2/research ./tools/research
go test ./...
go test -race ./...
go vet ./...
go -C third_party/chess test ./...
go -C third_party/chess test -race ./...
go -C third_party/chess vet ./...
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -o tmp/v2-stage-2/pandafish-linux-arm64 .
```

The Stage 2 implementation freeze is
`ffc5a15bbb8f492d94a19d64c29542397d2cec81` (chess tree
`1435c95b39235f34a75de10fbc2fc480b52a79e7`). Its Go 1.25.0 pure-Go
darwin/arm64 engine SHA-256 is
`252cd83070f73f4f18481a85f05f33c35295735080795d46309c74fd0a3abee3`.
The incremental runner SHA-256 is
`8930643e9f8b2fc6db352784b35db48ddca068062c6360ab1fb8df513f2b285a`.
The implementation is the proposed playing baseline for controlled identity
calibration. Acceptance for competitive experiments depends on that gate.
Both modules passed normal tests, native race checks and vet. Pure-Go native
and Linux ARM64 engine builds passed, as did a Windows ARM64 cross-build of
the runner. The rules vectors, fixed-depth parity, recovery fixtures and
independent native functional replays passed. The repository evidence audit
verified 68 inventories and 4,541 entries. Its historical v0.19 release
attachment was outside this verification.

Set `PANDAFISH_STOCKFISH` to the pinned Stockfish 19 executable and
`PANDAFISH_STOCKFISH_SHA256` to
`dc2f18c34ae962dff591b66147d220ec06e61d756b93d8a4f5e04fd8e55c251f`
to include the independent perft and controlled-game replay fixtures.
`TestNativeBaseline` in `./tools/research` takes executable paths in
`PANDAFISH_BASELINE` and `PANDAFISH_COMPARE`. `PANDAFISH_SIGNATURES`
optionally saves the reference signature and comparison status.

The repetition fix normalizes illegal en passant targets for game claims
and search history. It preserves Polyglot hashes. A threefold draw can now
be recognized when the first occurrence had an en passant target and no
legal capture. Move-free PGNs survive variation expansion. The engine
controller gives one worker exclusive use of the position and game table
until the result is collected. The controller retains publication rights
and legacy ponderhit still joins and restarts the worker. Seven fixed-depth
UCI cases and the deterministic ordinary and legacy-ponder wire cases match
v1.0. The Stage 5 feature still requires the work-preserving hit transition,
reply prediction, public option and separate qualification.

## Increment matches and replay

Each run uses one game slot, fresh processes per game and `GOMAXPROCS=1`.
Supply one standard startpos UCI move history per family. The manifest
hashes the opening input, runner and engine snapshots, records limits and
source revisions, and fixes the pair order and alternating first colors.
The reference and candidate trade colors from each identical history.

Set the candidate and reference paths to the same Stage 2 executable for
identity calibration. Set `stage2_source_revision` to its exact Git commit.
On a clean awake M2 on AC, start with these single-slot runs using the
calibration cohorts.

```sh
runner=tmp/v2-stage-2/pandafish-benchmark
engine=tmp/v2-stage-2/pandafish-stage2
evidence=tools/research/validation/v2-stage-2
"$runner" increment -dir tmp/v2-stage-2/pilot-screen \
  -candidate "$engine" -reference "$engine" \
  -candidate-revision "$stage2_source_revision" -reference-revision "$stage2_source_revision" \
  -openings "$evidence/openings/calibration-screen.txt" -seed 2026120705 \
  -base-ms 5000 -inc-ms 50 -rss-ms 500 -starts 16 -game-wall 55s -wall 17m -cpu 51m \
  -host "Apple M2 macOS 26.6.2 AC, single slot, idle preflight"
"$runner" increment -dir tmp/v2-stage-2/pilot-confirm \
  -candidate "$engine" -reference "$engine" \
  -candidate-revision "$stage2_source_revision" -reference-revision "$stage2_source_revision" \
  -openings "$evidence/openings/calibration-confirm.txt" -seed 2026120710 \
  -base-ms 10000 -inc-ms 100 -rss-ms 500 -starts 16 -game-wall 95s -wall 27m -cpu 81m \
  -host "Apple M2 macOS 26.6.2 AC, single slot, idle preflight"
```

The runner charges the active side from immediately before the position/go
write until the reader sees a newline-terminated bestmove. It sends UCI
millisecond floors and accounts internally in monotonic nanoseconds.
A move at exact expiry flags. Only an accepted on-time legal move receives
increment. Legal terminal results take precedence over claims. The client
claims available threefold and 50-move draws at the current position.
Insufficient mating material can make a flag a draw. The material checks
cover standard material cases. General dead positions that require
analysis of all future legal play remain a limitation. Caps are watchdogs
and leave unfinished evidence. Engine failures retain their results and
raw response/process records. Startup errors block further dispatch.

Audit the compact game record, PGN, monotonic deltas and retained pairs
through the pinned oracle.

```sh
"$runner" increment-audit -dir tmp/v2-stage-2/pilot-confirm \
  -stockfish /opt/homebrew/bin/stockfish \
  -stockfish-sha256 dc2f18c34ae962dff591b66147d220ec06e61d756b93d8a4f5e04fd8e55c251f \
  -wall 2m
```

The replay builds the legal histories from Stockfish's divided perft,
canonical positions and checkers. It reconstructs repetition, practical
material endings, current claims and clock arithmetic independently of the
engine's chess module. The PGN representation is checked against those
validated moves. The sampled RSS target is 64 MiB per process at 500 ms
cadence. The runner reports move p95/p99 and maximum, game p95 and maximum,
minimum pre-increment margin, RSS coverage and forced exits. Supplement
the per-attempt CPU and wall ledger with an outer CPU/wall measurement
that includes runner setup, checkpoint writes and independent replay.

Require all complete, independently replayed pairs and zero unexplained
flags, protocol failures, crashes or forced exits. Require positive clock
margins throughout, review the slowest move and minimum margins with the
host workload snapshot, and record the measured RSS and sample coverage.
A conservative final forecast must fit within 4.5 hours with recovery
margin, targeting at most 3.75 occupied hours for the full scheduled sample
(35.16 seconds per game including overhead). Count both tails and
uncertainty from the small identity samples. A second slot needs measured
justification and separate identity/replay/clock qualification. The
implemented increment dispatcher is single-slot, so multi-slot calibration
remains pending if single-slot throughput fails. Run 3+2 and low-clock
safety separately. One native reversed-color mate fixture passed at 1+0.05
and one passed at 3+2 under other host workloads. Each exercised a single
turn per game. A 3+2 attempt with a 5-second watchdog stopped before a
reply and remains charged. Practical-clock safety and throughput remain
unqualified.

## Recovery and pair analysis

Keep the run directory and restore the exact runner binary and host profile.
Resume with only `increment -resume -dir DIRECTORY`. Starts are charged
before child launch, journals and pair checkpoints are synced, and the OS
releases the run lock when the runner exits. A recorded interruption retries
both colors of that incomplete pair, with genuine scored engine faults
carried forward. A launch with missing result evidence retains its full
reservation and blocks dispatch. After independently documenting the
infrastructure cause, use `increment-resolve -dir DIRECTORY -start ID
-reason DESCRIPTION -evidence FILE` to attach that evidence, then resume.
Completed pair IDs and their offsets remain fixed. Keep real faults and all
superseded records. A watchdog requires diagnosis before further use of
that match lane.

The five outcome bins store total candidate half-points across a pair.
The estimate and sample SD use one score per family. The exact percentile
interval convolves the empirical five-bin distribution for the frozen
number of pairs. When fewer than ten pairs are outside the modal bin,
the runner applies the predeclared bounded-mean Hoeffding interval.
Fixtures verify the Pandatran published bins and bounded simulations.
The promotion rule remains a complete fixed sample, observed score at
least 55% and lower 95% bound above 50% for confirmation/final. The screen
retains its separate 53% triage rule.
[Qualification protocol](../tools/benchmark/README.md#analysis-and-decisions) ·
[Pandatran reference](https://github.com/philyawj/Pandatran/blob/9e7c4e976be2e3f3ba96eb03fcf416cc13f181b1/benchmarks/CONFIRMATION.md)

## Opening allocations and final commitment

Stockfish's CC0 `2moves_v2.pgn.zip` at revision
`37751b08db745aa02babfa74056dd1168b9da803`, SHA-256
`e31a105d07bbad4248eedab6ee2b91b95968eebf36c3d166b2f5ff370a181ea5`,
provides complete four-ply UCI histories after SAN replay. This shallow,
broad source supports the frozen sample. Inference applies to its sampled
opening distribution. Playable first moves are 1.e4, 1.d4, 1.Nf3 and 1.c4.
Family keys use the first four plies and merge exact positions across
histories at the approved boundary through the scheduled start. Position
identity includes legal en passant. The selected archive had 12,092 raw
four-ply families and 4,451 eligible families after filtering and the
historical exclusion audit. The original 16-ply and 8-ply capacities and
the Lichess comparison are preserved in the evidence ledger.
[Pinned Stockfish book](https://github.com/official-stockfish/books/tree/37751b08db745aa02babfa74056dd1168b9da803) ·
[Allocation and overlap evidence](../tools/research/validation/v2-stage-2/openings/opening-audit.json)

Each stage's 96 screening families are three successive blocks of 32,
assigned in file order before a hypothesis runs. Each 128-family
confirmation stays separate from its screens. The disjoint remaining
allocations comprise 16 calibration families, 32 integrated
prequalification families and 32 optional transfer families. The
allocations reserve statistical capacity. Later stage budgets determine
which lanes can run. Historical games and witnesses outside the tracked
sources remain a coverage limitation.

The 192-family final schedule is sealed. Stockfish independently validated
its starting histories in memory during sealing. The plaintext SHA-256 is
`4cf0e7bf668be4d7be3d2c922591744d383a51cc5caea2a04eefd9b05e81c697`.
The encrypted artifact SHA-256 is
`586da557c45c548d95638102dc5519efbe8f1a63625199872bcf2f8c2eb6c9f1`.
The owner-local, mode-0600 key is in `tmp/v2-stage-2/final-opening-key`
outside Git. Preserve that key in owner-controlled storage before
cleaning the workspace. The ciphertext uses Go's AES-256-GCM with
prefixed nonce and authenticated data `Pandafish v2 Stage 6 opening schedule`.
Once Stage 6 is authorized and its candidate and protocol are frozen,
the owner can authorize decrypting the JSON `pair_seed` and `openings`
against the plaintext commitment. No final family has been played.
[Encrypted schedule](../tools/research/validation/v2-stage-2/openings/final-schedule.sealed)

## Owner review and next authorization

The measured experimental subtotal is 0.2491 CPU-hours and 0.0066 occupied
benchmark host-hours, including three native runs with five charged engine
starts. The conservative Stage 2 ledger charges 0.30 CPU-hours, 0.01 host-hours
and 205 starts including controlled Go fixture attempts. No Stage 6 resources
were charged. [Detailed ledger](../tools/research/validation/v2-stage-2/README.md)

Resolve the controlled-host gate before selecting a competitive candidate.
After qualification and explicit Stage 3 authorization, start from the
accepted Stage 2 source and binary identity. Begin with fixed-work profile
and opportunity measurements on development inputs, then preregister one
search hypothesis using the assigned screening and confirmation cohorts.
The published v1.0 executable remains the primary final reference. Keep the
Stage 6 compute reserve and encrypted schedule for the authorized final
campaign.
