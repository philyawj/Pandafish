# Stage 2 M2 qualification

The owner resumed Stage 2 on 2026-12-08 after stopping the Pandamizu and
Fishtest workloads. The first check found the Mac on battery, with both chess
workloads absent. macOS reported AC power at 15:54:29 UTC after the owner
plugged in. The controlled host is a MacBook Air Apple M2 with four
performance cores, four efficiency cores and 16 GiB RAM, running macOS
26.6.2 build 25G83. Low Power Mode was off and macOS reported no thermal or
performance warning during the initial checks. The runner kept the host
awake through each measured match.
[Predeclared procedure](plan.md)

The timed runs use the original Stage 2 executable and runner identified in
the handoff. The two pilots use different frozen calibration files. The
matches use identity binaries, fresh processes, one search worker,
`GOMAXPROCS=1`, and 500 ms per-process RSS sampling. The canonical per-game
results contain UCI replies, PGN, clocks, child CPU and RSS. The original
trace journals and manifests, including the local host name, remain in
`tmp/v2-stage-2/`. The public copies omit the host name and retain the
original manifest digests. Per-game turns in the result files carry the
same observations as the local trace files.

## PGN draw replay correction

The first screening audit independently replayed legal moves and outcomes
but failed the PGN check on attempts 4, 13, 14 and 16. All four were draws.
The PGN lexer treated a number followed by a hyphen as a possible result
token. It failed to recognize the slash in `1/2-1/2`, causing the reader
to report an unfinished game for a valid draw movetext result. A focused
fixture reproduced this with the original lexer and verified decisive,
drawn and unfinished outcomes after the correction.

Commit `290f30325e5342c2a742e62107dd6c545f92dd01` fixes the lexer. The
corrected replay executable SHA-256 is
`4b873764d1536963031fc17094fb2afd57c044aacf455d1f1a56e8e1556b4853`.
Replaying the existing screening evidence passed all 16 games without
starting new matches. Both modules passed normal, race and vet checks
after the fix. Native and Linux ARM64 builds passed. The rebuilt native
engine SHA-256 is
`1ec9c9d3d648f80d57e150ab11abdd51843091e89588c052e1e85099c0422725`.
It matched the frozen playing engine in all seven fixed-depth probes
and the ordinary and legacy-ponder wire cases. The original play binaries
remain the match identities. [Screening replay records](pilot-screen) ·
[Post-fix parity](qualification/pgn-fix-parity.json)

## Initial pilots

| Clock | Complete pairs | Audited turns | Faults | Match wall | Aggregate match CPU | Move p99 | Max game | Minimum margin | Peak RSS |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 5+0.05 | 8/8 | 1,891 | 0 | 212.37 s | 173.32 s | 199.0 ms | 19.49 s | 627.9 ms | 16.3 MiB |
| 10+0.1 | 8/8 | 2,656 | 0 | 524.89 s | 474.42 s | 395.6 ms | 44.52 s | 923.4 ms | 17.7 MiB |

Both pilots used four first-white and four first-black pairs, with RSS
coverage in every game and all child exits clean. The screening profile
passed controlled single-slot calibration. The 10+0.1 games passed
legality, outcome, clock and resource accounting replay. Their timing
is diagnostic. macOS media analysis and Spotlight had reached a combined
1.77 cores at 16:06:07 UTC and were still active near the final games.
No competing chess processes were observed. The identity scores of
56.25% and 62.5% have broad bounded intervals and no strength meaning.

The affected one-slot 10+0.1 sample averaged 32.77 seconds of game wall
time. Pair averaging and the predeclared one-sided upper bound give 38.67
seconds per game before overhead. Even before contention is resolved,
that diagnostic projects 4.15 occupied hours for 384 games, or 4.56 hours
under the 10% sensitivity. It does not support a qualified single-slot
capacity claim and supplies a reason to test a second slot on a clean host.
[Screening evidence](pilot-screen) · [Confirmation evidence](pilot-confirm) ·
[Diagnostic forecast](analysis.json)

## Controlled two-slot calibration

The sustained media and Spotlight activity subsided before dispatch.
AC power held and sampled thermal status remained clear. macOS background
services showed short CPU bursts during the longer pilot. The same
`duetexpertd` process accumulated 18.9 CPU-seconds across 66 seconds
between the two high snapshots. The earlier sustained media and
Spotlight workload was absent during those timed starts. Media analysis
returned after the pilot, near the end of the short low-clock repeat.
[Host samples](qualification/two-confirm-host-samples.txt) ·
[Final host sample](qualification/final-host.txt)

Each profile reuses its eight calibration families, with four complete
reversed-color pairs per slot and two starts of each first-color assignment
within each slot. The Go dispatcher assigns adjacent source pair IDs to
alternate slots. Each frozen Go runner writes and audits its own schedule,
start ledger and pair checkpoints. The outer timer charges shared host
wall once and includes CPU from both slots.

| Clock | Complete pairs | Audited turns | Match wall | Aggregate match CPU | Worst slot move p99 | Max game | Minimum margin | Peak RSS |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 5+0.05 | 8/8 | 1,730 | 113.51 s | 164.59 s | 199.0 ms | 17.41 s | 738.2 ms | 15.2 MiB |
| 10+0.1 | 8/8 | 2,430 | 255.18 s | 447.38 s | 403.1 ms | 44.03 s | 951.4 ms | 16.7 MiB |

All 32 games passed independent replay, with zero faults, exclusions or
forced exits and complete RSS coverage. At 5+0.05, throughput increased
87.1% over the clean single-slot control. At 10+0.1, it exceeded the
favorable CPU-time-only serial reference by 82.6%. Aggregate CPU per game
fell 5.0% and 5.7%. Worst-slot p99 rose less than 0.1% at 5+0.05 and 1.9%
at 10+0.1. Both profiles met the predeclared two-slot resource and clock
tolerances. The 10+0.1 identity scored 50% across eight pairs with a
bounded interval of 0% to 100%.
[Screen dispatch](qualification/two-screen-dispatch.json) ·
[Confirmation dispatch](qualification/two-confirm-dispatch.json)

The conservative capacity forecast uses the slower slot's one-sided
95% upper game-time estimate across its four pair means. It charges
sequential replay, dispatch overhead and one fixed minute. The base
384-game forecast is **2.46 host-hours and 3.80 CPU-hours**. With 10%
more per-game work it is **2.70 host-hours and 4.18 CPU-hours**, leaving
**1.80 host-hours, 4.82 CPU-hours and capacity for all 96 reserved
recovery starts** under the primary Stage 6 envelope. The capacity
model applies to this host, opening distribution and two-slot protocol.
Stage 5 still needs to check the eventual candidate's timing.
[Reproducible analysis](analysis.json)

## Separate practical clocks

The 3+2 run used a development-only family during the observed maintenance
load. One game drew by repetition after 106 measured turns. The reverse
color advanced 202 measured turns and reached the 12-minute wall watchdog.
The watcher retained the unfinished game and reported no complete pair.
The focused Stockfish prefix audit verified all 308 turns and both clock
traces. The smallest pre-increment margin was 19.90 seconds.
[3+2 raw records and prefix audit](practical-3plus2)

The 80 ms + 5 ms stress fixture flagged in both color assignments under
maintenance and in both assignments after an idle preflight. The repeat
flags occurred with 12.31 ms and 12.89 ms remaining. No bestmove arrived
before those deadlines. The host snapshot after the short repeat showed
media analysis active again. Independent replay verified all four
forfeits. The observations leave the cause of the individual response
tails unresolved. They establish a reliability limit at this very short
control and remain relevant to Stage 5 short-clock qualification.
[First stress pair](practical-low) · [Repeat stress pair](practical-low-clean)

## Cumulative ledger

The resumed work measured 0.6891 CPU-hours and 0.6446 occupied host-hours
and started 70 native games. That includes the contended initial
confirmation, all practical attempts, the two-slot pilots and replay.
The previous stage measured 0.2491 CPU-hours, 0.0066 occupied host-hours
and five native starts. The cumulative measured totals are **0.9382
CPU-hours, 0.6512 occupied host-hours and 75 native starts**.

The conservative debit is **1.03 CPU-hours, 0.66 host-hours and 323
starts**. This retains the prior charges and includes 48 additional
controlled Go fixture starts and 0.04 CPU-hours for the resumed
validation and short diagnostics. Under the existing Stage 2 ceilings,
4.97 CPU-hours, 3.34 host-hours and 189 starts remain.

From the repository root, reproduce the aggregate and forecasts from the
committed canonical results and timer receipts.

```sh
stage2_evidence=tools/research/validation/v2-stage-2/m2-qualification
go run "$stage2_evidence/analyze.go" -fixture-starts 48 -capacity pilot-confirm "$stage2_evidence"
```

The 192-family final commitment retains SHA-256
`586da557c45c548d95638102dc5519efbe8f1a63625199872bcf2f8c2eb6c9f1`.
No final game started.
