# H2 development diagnostics

Frozen source `509387ebee99a1672671d60f7835afc41b2089a3` and chess tree
`3fe2dcaae99717caf083dc1d56c2ce95a22f7809` build native SHA-256
`a7aadc7c28a42415f11ca6776b9d81ffcfe96d2a741dc713db9d849938753701`.
The pure-Go Linux ARM64 SHA-256 is
`ad6335b224c917135140321b34bb47e914d493bb30d3877caaecf0bcdb8fa471`.
Both modules passed normal, race and vet checks, including independent
Stockfish rules checks and recovery replay. Seven UCI fixed-depth cases
and the legacy ponder wire behavior reproduce on the clean candidate
rebuild.
[Build and activation](h2-build-activation.txt) · [Validation](h2-validation)

811 of 1,145 historical roots (70.83%) had a nonzero score change.
The three phase bands had 190/393, 162/257 and 459/495 active.
The mean absolute delta among active roots was 15.18, 12.84 and 9.60
cp respectively. The largest absolute delta was 51 cp. The independent
mailbox implementation compares both orientations through seeded legal
trajectories. The open bishop has 12 eligible destinations for 36 cp.
Two friendly pawns block both backwards diagonals, leaving seven
destinations for 21 cp. A black pawn removes two destinations of a
White knight. The original hand-written bishop-wall expectations
counted an extra square in both orientations. The 24 cp assertions
failed, and were corrected to 21 cp after recounting. The runtime
code and frozen weights kept their original behavior.
[Initial expectations](h2-focused-initial.txt) · [Corrected checks](h2-focused.txt)

The archived `u4xtX1iv` position had the recorded live 33.Ne1 decision.
Replayed cold with full history, the entry engine instead chooses
33.b4 and H2 chooses 33.h3 at depth four. Both choose 33.Qf4 at depth
six, with scores of +93 cp for the entry and +87 cp for H2. Depth and
live search context can change the root choice independently of
mobility. This witness supports examining quiet activity without
showing that the historical error came from missing mobility.
Fixed-depth wall fields were gathered under a host hold and have no
performance weight.
[Historical review](../../../benchmark/live/v0.22-campaign-review-20261120/REVIEW.md) ·
[Development controls](h2-controls.json) · [Fixed-depth outputs](h2-depth)

The first H2 host inspection found sustained `mediaanalysisd` and
`VTDecoderXPCServ`, with a combined load exceeding one CPU core.
Controlled measurement waited for a quiet M2 sample.
[Initial observation](h2-performance-host-before.txt) ·
[First recheck](h2-performance-host-recheck-1.txt) ·
[Second recheck](h2-performance-host-recheck-2.txt)

## Controlled continuation

After media processing subsided, the AC-powered M2 ran all three
alternating pairs and the timed reference review with a clear thermal
status and no heavy competing process in the sampled windows.
The static evaluator rose from a median 50.90 to 72.25 ns per call
with zero bytes and allocations in both actors. On the warm cohort,
all 1,145 positions completed depth five in every batch. Each actor
repeated its scores, moves and node totals. H2 changed 858 rows,
increased nodes by 2.06% and increased elapsed by a median 7.98%.
Its median throughput was 5.48% lower, within the frozen 15% cost
boundary. This measures one historical trajectory and includes
changes to the tree. It does not predict a particular equal-time
match score.
[Quiet preflight](h2-performance-host-recheck-6.txt) ·
[In-batch host observation](h2-performance-host-during.txt) ·
[Timing records](h2-performance) · [Warm report](h2-warm/report.json)

The eight development positions supplied seven finite cases and one
mate. Mean thresholded loss was 12.43 cp for the entry and 6.29 cp
for H2, driven by the one historical witness (65 to 22 cp of
thresholded loss). On that position H2 selected 33.h4 at depth five
and the entry selected 33.b4 at depth five. At depth six they chose
the same move. The quiet-wall control changed the selected move,
with both moves inside the reference tolerance. The remaining
choices matched, including immediate mate, the pinned bishop
and pinned en passant. There were no timed overruns or new losing
mates. All timed controls were White to move. Black orientation
is checked separately by the mailbox, mirrored board and legal
search tests.
[Timed and independent reference records](h2-reference)
