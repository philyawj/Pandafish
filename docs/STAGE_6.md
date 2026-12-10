# Pandafish v2 Stage 6 qualification

**Stage 6 passed.** The exact `Pandafish v2.0-rc1` passed the held-out
decision and mandatory runtime gates. The verified version-only v2.0
build and all six reproducible packages are ready for owner review in
[PR #50](https://github.com/philyawj/Pandafish/pull/50).
The original journals completed under the validated host amendment.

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
four attempts were interrupted at that checkpoint.

The host's fifth sample in the next two-minute observation reported
Spotlight at 129.0% of one core while both match slots were idle. The
original dispatches held pending a stable window. All valid attempts
remain part of the qualification record.
[Host receipts](../tools/research/validation/v2-stage-6/checks/host)

The owner disabled volume indexing and searching. A read-only status
check confirmed the change across the listed volumes. Five consecutive
samples from 04:13:28 to 04:15:28 UTC passed preflight. Both original
journals resumed at 04:15:46 UTC. Core Spotlight reached 129.0% of one
core at 04:19:16 UTC, so the frozen monitor stopped both runners again.
The journals then held 15 complete pairs and 39 charged launches, including
eight replacement launches. Six attempts were interrupted and three
finished games in those pairs were superseded. The retained pairs have
zero recorded engine faults and complete RSS samples.

The subsequent 15-minute readiness check sampled every 30 seconds. Core
Spotlight or media analysis exceeded the frozen threshold in 13 of 31
samples while both slots were idle. Media analysis peaked at 145.0% of
one core. The longest clean span covered eight consecutive samples over
about 3.5 minutes. The repeated holds motivated the prospective amendment.
All further dispatch used the same manifests and original attempt ledgers.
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
The interval takes the percentiles of the exact distribution of 192 draws
with replacement from the empirical five-bin pair distribution. It treats
the disjoint opening families as the independent units and preserves the
color pairing. The conservative fallback was unnecessary. The observed
score and the lower bound passed the prespecified 55% and 50% requirements.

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
`tmp/v2-stage-6/private/frozen`. The campaign used this allocation once.
Future development requires separate opening families.
[Recovery and output paths](../tools/research/validation/v2-stage-6/RUNBOOK.md#primary-campaign-and-recovery)

## Verified checks on the original one-processor and correctness profiles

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
- The exact RC rebuilt on all six targets with CGO disabled. Its target
  formats and hashes match the Stage 5 build coverage. The closing
  checkout rebuilt to the exact frozen Darwin ARM64 hash. Native coverage
  is Darwin ARM64. The other five targets have cross-build coverage.
  The final v2.0 distribution has separate build and native package receipts.

## Sustained native runtime disposition

Both M2 runs completed ten cycles and clean process exits. The first
reported an unloaded stop at 60.04 ms and lost node telemetry because
the tournament pipe reader filters `info` lines. One repeat retained
the workload, one logical Go processor per engine, timing method and
targets. It added the exact RC's existing wire recorder after the
pipe-timed response to capture search work and locate response delays.

| Corrected 31-minute soak | Ping p99 / max (180 each) | Stop p99 / max (5 each) | Target |
| --- | ---: | ---: | ---: |
| Unloaded | 77.01 / 77.01 ms | 72.31 / 72.31 ms | 50 ms |
| One defined contender | 74.37 / 75.22 ms | 64.01 / 64.01 ms | 100 ms |

All 39 unloaded pings above 50 ms occurred during sustained ordinary
`go infinite`. Three of five corresponding stops exceeded 50 ms. With
five observations per condition, the reported stop p99 is the maximum.
The 72.31 ms stop comprised 55.24 ms before command handling, 17.06 ms
from handler to `bestmove` write and 0.021 ms to the pipe reader. This
localizes the delay to command scheduling and result publication on the
single-processor search profile. The amended host monitor registered
neither a material interference event nor a reported thermal limit. The
power and thermal observations are external proxies recorded in the log.

The corrected run measured 1.283–1.382 million nodes per second during
active phases, with 95.87%–96.83% of one core sampled. Idle and parked
phases stayed below 0.20% of a core. Peak RSS was 14,176 KiB. The
scheduler showed at most nine live goroutines over 16 samples. All hit,
replacement, cancellation and teardown transitions completed. The
bounded clock and dedicated pondering results above retain their pass
status. The one-processor profile failed the sustained unloaded latency gate.
[Initial soak](../tools/research/validation/v2-stage-6/native-soak-initial)
· [Corrected soak and wire evidence](../tools/research/validation/v2-stage-6/native-soak-corrected)

The prospective runtime continuation used the exact RC to compare one
and two Go processors with the unset deployment default. The default
selected eight processors on the M2 and retained one chess search worker.
Both bounded default cells met the 50 ms limit, with and without wire
recording. The traced one-processor run still delivered its slowest stop
to the handler after 50.030 ms, and the untraced one-processor run also
exceeded the unloaded ping target. The unset runtime was selected before
the full deployment-profile qualification.
[Continuation protocol and resource transfer](../tools/research/validation/v2-stage-6/RUNTIME_CONTINUATION.md)
· [Diagnostic matrix and wire receipts](../tools/research/validation/v2-stage-6/native-runtime-matrix)

The full deployment-profile soak passed all ten cycles in 31 minutes
15 seconds. Go used its unset default in both processes. The last five
cycles ran with the defined continuously active second engine, whose
process used 931 CPU-seconds. Use the unset Go default for the qualified
M2 runtime profile. The primary match used `GOMAXPROCS=1`.

| Deployment-profile soak | Ping p99 / max (180 each) | Stop p99 / max (5 each) | Target |
| --- | ---: | ---: | ---: |
| Unloaded | 0.610 / 0.719 ms | 0.648 / 0.648 ms | 50 ms |
| One defined contender | 0.213 / 0.272 ms | 0.215 / 0.215 ms | 100 ms |

CPU use was 96.84%–97.54% of one core during active phases and below
0.24% while idle or parked. Throughput was 1.238–1.393 million nodes
per second. Sampled RSS peaked at 16,080 KiB. Scheduler samples held at
15–16 live goroutines after startup. Both processes exited cleanly, and
all hit, cancellation and replacement transitions passed. The longest
stop spent 0.041 ms before command handling. Host CPU idle ranged from
33.25% to 92.90%. The guard recorded no thermal warning or sustained
interference. The native power and thermal logs are operating-system
observations. The separate trace-off latency fixture passed with worst
observed latency 0.318 ms across its unloaded and contended lanes.
[Deployment soak, wire and latency receipts](../tools/research/validation/v2-stage-6/deployment-runtime)

The deployment practical-clock fixtures passed all eight prescribed
prefixes across both colors and both ponder settings. Stockfish
independently checked all 56 counted engine turns with zero flags,
14 ponder hits and 10 drained misses. Minimum pre-increment margins
were 157.095 seconds at 3+2 and 3.668 seconds at 5+0.05. In the first
deployment run, the Black 5+0.05 control delivered legal mate on turn
eight. Stockfish confirmed checkmate and the wire recorded a clean exit.
The corrected deterministic ponder-off peer followed legal predicted
replies, so both colors at both clocks completed their full prefixes.
The original failure, its trace and the terminal-position check are retained.

The frozen RC matched all seven ordinary fixed-work requests across the
benchmark and deployment scheduler settings. The pinned actual offline
lichess-bot client passed both ponder settings on the RC and on the final
archive build. Each run independently checked ten plies. The client verified
default-off play, legal reply prediction, hit continuity, miss drain,
actual-position reconstruction, clock propagation, reconnect and teardown.
The RC hit retained generation 3 and 3,122 nodes at depth 3, then
finished at depth 7 and 410,861 nodes. The release hit retained
generation 3 and 3,283 nodes at depth 3, then finished at depth 7 and
410,318 nodes. These are timed protocol observations. Fixed-work parity
uses a separate deterministic fixture.
[Clock and RC client results](../tools/research/validation/v2-stage-6/deployment-runtime)
· [Final client results](../tools/research/validation/v2-stage-6/release-verification)

## Version-only release and platform coverage

The final v2.0 build commit is
`9d014da7832e944b25617895bebaaa5b4744e5d6`. After normalizing the UCI
name, the 57 production source and module entries matched the RC bytes.
The archive's native executable has SHA-256
`be15ccfc3ac99fd660f3e5cd87c60ba08d8ca4b69f66bc89c09fae6f684ea0c7`.
Its UCI transcript and all seven fixed-work requests matched the frozen RC
after name normalization. Both modules passed normal, race and vet checks
on the final source. Two clean exports produced identical executables,
archives, manifest and checksum list. All archives passed structural
verification. The extracted Darwin ARM64 executable passed native UCI
smoke and offline client checks. Darwin AMD64, Linux ARM64, Linux AMD64,
Windows ARM64 and Windows AMD64 have cross-build and package coverage.
Their native tests remain pending separate access.
[Full source identities, hashes and local paths](../tools/research/validation/v2-stage-6/HANDOFF.md)

## Resource ledger and review boundary

| Debit | Aggregate CPU-hours | Occupied benchmark host-hours | Charged starts |
| --- | ---: | ---: | ---: |
| Final primary campaign and independent replay | 2.895 | 1.595 | 777 |
| Runtime, development fixtures, integration and closing work | 2.119 | 1.831 | 333 |
| Stage 6 total | 5.014 | 3.426 | 1,110 |
| Project cumulative | 15.658 | 9.588 | 4,768 |

The final campaign started 393 games and audited 384 counted games.
The fixture allowance includes both native soak attempts, the 37
development host-validation charges, both-module checks and the earlier
clock and offline-client fixtures. The aggregate ledger includes the
initial cache failure, all interrupted starts, and setup and evidence
allowances. Idle host holds are outside occupied time. The completed
campaign preserved its ledger and transferred unused capacity
prospectively. Stage 6 and the project stayed within their ceilings.
[Final resource accounting](../tools/research/validation/v2-stage-6/RESOURCE_ACCOUNTING.md)

The owner review includes the exact RC, version-only build, immutable
holdout record and prepared assets. The final allocation is consumed.
The publication runbook covers merged-source and asset verification,
annotated tag creation and release verification after separate authorization.
[Proposed release notes](../tools/research/validation/v2-stage-6/PROPOSED_RELEASE_NOTES.md)
· [Publication runbook](../tools/research/validation/v2-stage-6/RUNBOOK.md#packaging-and-publication-handoff-after-qualification)

[Checkpoint ledger and receipts](../tools/research/validation/v2-stage-6/checks)
· [Native clock and resource receipts and cumulative ledger](../tools/research/validation/v2-stage-6/runtime-checkpoint)
· [Owner recovery checkpoint and cumulative ledger](../tools/research/validation/v2-stage-6/owner-resume-checkpoint)
