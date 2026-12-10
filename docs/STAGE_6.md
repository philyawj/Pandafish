# Pandafish v2 Stage 6 qualification

The held-out strength and replay gates passed. The final release gate
awaits sustained native runtime qualification and the version-only
rebuild. Background media analysis
interrupted the initial two-slot dispatch. The original journals resumed
twice. Core Spotlight interrupted both resumed dispatches, including the
recovery after the owner disabled volume indexing and searching.
The journals completed under the subsequently validated amendment.

## Entry and holdout

[PR #49](https://github.com/philyawj/Pandafish/pull/49) merged into remote
`main` at `a5f284a916ccaeef4d48c2fdb815bf398cb56a60`. The Stage 6 branch
starts at that commit. Go 1.25.0 clean exports reproduced the RC Darwin and
Linux ARM64 executables, original v1.0 and qualified native runner. A build
of reviewed Stage 5 main matched the frozen RC bytes. The RC handshake
reported `Pandafish v2.0-rc1` and `Ponder` default `false`.
[Exact authorization](../PROMPTS.md#pandafish-v20--stage-6-final-independent-qualification-distribution-packaging-and-release-review)
· [Frozen protocol, source identities and digests](../tools/research/validation/v2-stage-6/PLAN.md)

The final allocation authenticated against both Stage 2 commitments. All
192 families are assigned exclusively to this qualification. The local
prelaunch and runner manifests match apart from creation timestamps.

| Slot | Families | Frozen manifest SHA-256 | Runner manifest SHA-256 |
| --- | ---: | --- | --- |
| 1 | 96 | `748229aec92f832739d8af06cc53fd86a5bf210d23f88001a97939d27374acee` | `992906826df94b619ecf386c86f83c5aa2ee6d89cb5062999e1f6e851581fa7e` |
| 2 | 96 | `6c5712ec391ecb897d5c9c1f49a265433a8b6e60a30c519cf4b8d656df5644c7` | `443c4d7fd6687970fe9c1a7050b2f0333194ee77a3306c76206460456e3e2c6e` |

## Interrupted play and recovery

At 03:40:57 UTC on December 10, macOS media analysis reached 93.2% of
one core and `corespotlightd` reached 102.8%. The controller signaled both
qualified runners to stop. Each slot completed one pair. Slot 1 charged
four starts and slot 2 charged three. After two clean samples, both slots
resumed at 03:52:52 UTC. At 03:56:22 UTC `corespotlightd` reached 152.0%
of one core and both runners stopped. The two journals then held eight
complete pairs, with zero recorded engine faults or missing RSS samples
in those pairs. There are 22 charged launches, including four replacement
starts. Two finished games from interrupted pairs were superseded, and
four attempts were interrupted. Independent replay awaits the full sample.
The final score, interval and Elo estimate remain pending.

The host's fifth sample in the next two-minute observation reported
Spotlight at 129.0% of one core while both match slots were idle. The
campaign and native runtime checks need a stable host window. The original
holds and all valid attempts remain part of the qualification record.
[Host receipts](../tools/research/validation/v2-stage-6/checks/host)

The owner disabled volume indexing and searching. A read-only status
check confirmed the change across the listed volumes. Five consecutive
samples from 04:13:28 to 04:15:28 UTC passed preflight. Both original
journals resumed at 04:15:46 UTC. Core Spotlight reached 129.0% of one
core at 04:19:16 UTC, so the frozen monitor stopped both runners again.
The journals hold 15 complete pairs and 39 charged launches, including
eight replacement launches. Six attempts were interrupted and three
finished games in those pairs were superseded. The retained pairs have
zero recorded engine faults and complete RSS samples.

The subsequent 15-minute readiness check sampled every 30 seconds. Core
Spotlight or media analysis exceeded the frozen threshold in 13 of 31
samples while both slots were idle. Media analysis peaked at 145.0% of
one core. The longest clean span covered eight consecutive samples over
about 3.5 minutes. The full primary comparison and clean 30-minute soak
await a stable host window. All further dispatch uses the same manifests
and original attempt ledgers.
[Owner recovery receipts](../tools/research/validation/v2-stage-6/owner-resume-checkpoint/host)

## Prospective host amendment

The owner authorized a prospective change to host readiness and
interruption criteria. The new policy uses measured aggregate idle,
sustained pressure, corroborating timing and clock telemetry, and
explicit thermal and power limits. The completed original pairs and
the journal manifests stay in the original campaign. The two matched
development identity lanes completed and independently replayed 16
games with zero faults. Under two extra single-worker searches, worst
slot p99 was 395.89 ms and minimum clock margin was 884.87 ms. The
original journals resumed after the policy was validated. The final
comparison used all 192 pairs, independent replay and the prespecified
statistical gate. Closing timing and capacity checks passed across both
operational epochs.
[Frozen amendment and fixture decision](../tools/research/validation/v2-stage-6/HOST_POLICY.md)

## Independent held-out decision

The frozen RC scored **80.34%** against the original Pandafish v1.0 at
10+0.1. The 192 prescribed opening pairs produced **283 wins, 51 draws
and 50 losses** across 384 counted games. The five pair bins for
0%, 25%, 50%, 75% and 100% scores were **4 / 7 / 36 / 42 / 103**.
The exact pair percentile 95% interval was **76.69%–83.85%**. The
relative logistic Elo estimate is **+244.5** with a transformed interval
of **+206.9 to +286.2**, for this measured matchup and clock profile.
The family is the resampling unit. The observed score and the lower
bound passed the prespecified 55% and 50% requirements.

Both shards completed 96 pairs and independently replayed all 192
counted games per shard with the pinned Stockfish oracle. The 393
launches included 12 replacement starts and nine excluded attempts,
comprising six interrupted games and three finished games from
interrupted pairs that were superseded. The 384 counted games had zero
unfinished games, forfeits, engine faults and forced exits. The minimum
pre-increment margin was 766.45 ms. The slowest move response was
438.85 ms. Peak sampled RSS was 20,192 KiB, with coverage on all games.

| Counted host epoch | Games | Move p99 | Margin p01 | CPU per occupied slot-second |
| --- | ---: | ---: | ---: | ---: |
| Original interruption policy | 30 | 403.159 ms | 1,124.48 ms | 0.9053 |
| Amended interruption policy | 354 | 403.152 ms | 981.38 ms | 0.9072 |

The two epochs met the prospective comparability checks. The actor bytes,
clock, opening and recovery rules are identical across both epochs. All
192 families are consumed. Raw schedules, PGNs, game records, clock
traces and attempt journals remain in owner-local custody.
[Decision and independent replay receipts](../tools/research/validation/v2-stage-6/final-primary)

The recovery uses the original slots. Their start ledgers, raw UCI clock
records, compact PGNs and attempt IDs stay in owner-local
`tmp/v2-stage-6/private/campaign`, with the matching frozen manifests in
`tmp/v2-stage-6/private/frozen`. The remaining pairs use this same
allocation. Future development requires separate opening families.
[Recovery and output paths](../tools/research/validation/v2-stage-6/RUNBOOK.md#primary-campaign-and-recovery)

## Verified checks and pending gates

- Both Go modules passed normal tests, race tests and vet. The pinned
  Stockfish rules tests passed. The existing 596-position independent
  vectors passed legal move/tag, child FEN/hash, terminal status and
  depth-two perft checks. Ordinary UCI signatures matched H5.
- Controlled-clock pondering and seeded lifecycle checks passed. The
  actual pinned offline lichess-bot client passed both ponder settings and
  10 independently checked plies. The hit stayed on generation 3, with
  4,096 nodes at completed depth 3 before the hit and 410,342 total nodes
  at depth 7 after it. The miss, reconnect and teardown paths passed.
- The native latency fixture passed unloaded and with one defined
  single-worker contender. Unloaded ping and stop p99 were 13.64 and
  8.67 ms. Contended p99 was 5.79 and 0.91 ms. Worst observed latency was
  14.09 ms. Idle and parked workers used zero measurable CPU in their
  10-second samples. Active search used 99.93% of one core and peak RSS
  across the resource fixture was 12,944 KiB.
- All eight 3+2 and 5+0.05 practical prefixes passed Stockfish legality and
  clock checks across both colors and both ponder settings. Across 56
  engine turns there were zero flags, 14 hits and 10 drained misses. The
  smallest pre-increment margins were 157.093 s at 3+2 and 3.674 s at
  5+0.05. Spotlight intermittently exceeded one core during this clock
  run. The evidence characterizes the observed responses under those
  conditions. The historical 80 ms + 5 ms profile remains outside the
  qualified envelope.
- The first 31-minute M2 soak completed all lifecycle phases and captured
  CPU, RSS and goroutine stability. The pipe reader discarded UCI info
  lines, which made the fixture's node-count channel empty. The run also
  recorded an unloaded stop at 60.04 ms, beyond its 50 ms target. One
  repeat uses the same workload and limits with the exact RC's existing
  wire recorder to recover node counts and separate handler and transport
  timing. Both attempts remain part of the record. Native execution
  coverage is Darwin ARM64. Other native targets require separate access
  and authorization.
- The exact RC rebuilt on all six targets with CGO disabled. Its target
  formats and hashes match the Stage 5 build coverage. The final v2.0
  identity and six prepared distribution packages depend
  on completion of the mandatory strength and runtime gates. The release
  remains at the frozen RC identity. Publication readiness is pending.

The first dispatch used 160.85 CPU-seconds and 90.16 occupied host-seconds
on its outer receipt. The first resume added 377.38 CPU-seconds and 210.48
occupied host-seconds. The bounded native checks added 132.99 CPU-seconds,
157.26 host-seconds and 20 fixture charges, including eight clock fixtures,
eight independent prefix checks and four process fixtures. The second
resume added 384.16 CPU-seconds and 210.18 occupied host-seconds. With the
134-start conservative fixture allowance, Stage 6 has charged 0.385
CPU-hours, 0.201 occupied benchmark host-hours and 173 starts. The project
cumulative debit through this checkpoint is 11.028 CPU-hours, 6.363
occupied benchmark host-hours and 3,831 starts. Both Go modules passed
the follow-up normal, race and vet checks. The Stage 5 parity fixture
reproduced its prior signature receipt byte for byte after preparation
of the release-version parity check.
The ledger includes the early default-cache build failures, corrected
workspace-cache builds and allowances of 120 CPU-seconds and approximately
32 host-seconds for untimed setup and evidence processing. Idle host holds
stay outside occupied time.
[Checkpoint ledger and receipts](../tools/research/validation/v2-stage-6/checks)
· [Native clock and resource receipts and cumulative ledger](../tools/research/validation/v2-stage-6/runtime-checkpoint)
· [Owner recovery checkpoint and cumulative ledger](../tools/research/validation/v2-stage-6/owner-resume-checkpoint)
