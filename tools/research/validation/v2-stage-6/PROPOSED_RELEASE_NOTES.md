# v2.0

Proposed release notes for owner review.

Pandafish v2.0 keeps the standard-chess engine, UCI interface and tournament
tools in Go. It combines history-based quiet-move ordering and guarded
late-move reductions with contextual tapered positional evaluation. The
extended evaluation covers pawn structure, minor-piece activity, rook
files, king shelter and coordinated pressure. Correctness work covers
position transitions, repetition, draws and search-session ownership.
[Engine behavior](https://github.com/philyawj/Pandafish/blob/v2.0/docs/ENGINE.md)

Genuine UCI pondering is disabled by default. An explicit ponder search
retains its generation, completed work and search state across
`ponderhit`. The engine starts charging its own clock at receipt of
the hit. The pinned offline lichess-bot client passed hit continuation,
miss recovery, reconnect and teardown. The qualification records protocol
and runtime behavior for the measured configurations.
[Ponder evidence](https://github.com/philyawj/Pandafish/blob/v2.0/tools/research/validation/v2-stage-5/PONDER.md) · [Final verification](https://github.com/philyawj/Pandafish/blob/v2.0/docs/STAGE_6.md)

## Held-out strength

The tested binary was `Pandafish v2.0-rc1`, source
`f316477032f50615a445d3f40203fe8b895ebc07`, native SHA-256
`20b950cb52a12376799162af1b05242a597d47c69f2cd91304166fa1a068932b`.
The native M2 match used 192 independent reversed-color families,
384 games at 10+0.1, one search worker, `GOMAXPROCS=1` and pondering off.

| Opponent | W / D / L | Unfinished | Forfeits | Completed score |
| --- | --- | --- | --- | --- |
| Original Pandafish v1.0 | 283 / 51 / 50 | 0 | 0 | 80.34% |

The exact paired 95% interval was 76.69%–83.85%. The relative logistic
Elo estimate was +244.5, with a transformed interval of +206.9 to
+286.2 for this matchup and clock profile. Stockfish independently
replayed all 384 counted games. The Go runner enforced strict increment
clocks, durably tracked all starts and preserved valid pairs through
three infrastructure interruptions. The prospective host-policy
amendment passed independent identity checks and the two host epochs
passed timing comparability.
[Full qualification evidence and exact identities](https://github.com/philyawj/Pandafish/blob/v2.0/docs/STAGE_6.md#independent-held-out-decision)

Earlier independent samples at 10+0.1 remain separate. Stage 4B's H5
candidate scored 78.39% across 192 games against original v1.0
(paired 95% interval 72.92%–83.59%) and 80.47% across 256 games against
the Stage 4 engine (75.59%–85.16%). The integrated Stage 5 RC scored
80.47% across 64 separate games against original v1.0 (71.09%–89.06%).
[Stage 4B results](https://github.com/philyawj/Pandafish/blob/v2.0/docs/STAGE_4B.md) · [Stage 5 prequalification](https://github.com/philyawj/Pandafish/blob/v2.0/tools/research/validation/v2-stage-5/INTEGRATED.md)

## Runtime and platform coverage

Leave `GOMAXPROCS` unset for the qualified native M2 deployment profile.
Go 1.25.0 selected eight logical processors for scheduling. Chess search
uses one worker. In the 31-minute soak, unloaded ping and stop p99 were
0.61 and 0.65 ms. With one additional active search process, they were
0.21 and 0.21 ms. Peak RSS was 16,080 KiB. Idle and parked phases stayed
below 0.24% of one core. The earlier one-processor soaks exceeded the
unloaded target and are preserved in the qualification record. The
deployment profile's seven fixed-work cases matched the competitive
one-processor profile.

The native M2 clock prefixes covered 3+2 and 5+0.05, both colors and
both ponder settings, with independent legality checks and zero flags.
The 80 ms + 5 ms profile is outside the qualified envelope. The pinned
actual offline lichess-bot client passed on both the RC and the v2.0
archive executable. The version-only rebuild preserved the normalized
production source and fixed-work depth, score, move, nodes and PV.
[Native checks and limitations](https://github.com/philyawj/Pandafish/blob/v2.0/docs/STAGE_6.md#sustained-native-runtime-disposition)

The v2.0 executable builds with CGO disabled for macOS, Linux and Windows
on ARM64 and AMD64. All six archives reproduced byte-for-byte. Native
runtime coverage is Darwin ARM64. Native tests on the other five targets,
including Raspberry Pi and Windows, remain pending separate authorization.
Each archive contains the platform executable, `LICENSE` and
`THIRD_PARTY_NOTICES.md`. The proposed assets include `SHA256SUMS`
and the build manifest.
[Distribution identities and validation](https://github.com/philyawj/Pandafish/blob/v2.0/tools/research/validation/v2-stage-6/HANDOFF.md)
