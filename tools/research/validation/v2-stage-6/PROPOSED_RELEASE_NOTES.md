# v2.0

Draft for owner review. Publication awaits the sustained native runtime
gate, version-only rebuild and verified distribution assets.

Pandafish v2.0 keeps the standard-chess engine, UCI interface and tournament
tools in Go. It combines history-based quiet-move ordering and guarded
late-move reductions with contextual tapered positional evaluation. The
extended evaluation covers pawn structure, minor-piece activity, rook
files, king shelter and coordinated pressure. Correctness work covers
position transitions, repetition, draws and search-session ownership.
[Engine behavior](../../../../docs/ENGINE.md)

Genuine UCI pondering is disabled by default. An explicit ponder search
retains its generation, completed work and search state across
`ponderhit`. The engine starts charging its own clock at receipt of
the hit. The pinned offline lichess-bot client passed hit continuation,
miss recovery, reconnect and teardown. The qualification records protocol
and runtime behavior for the measured configurations.
[Ponder evidence](../v2-stage-5/PONDER.md) · [Final verification](../../../../docs/STAGE_6.md)

## Held-out strength

The tested binary was `Pandafish v2.0-rc1`, source
`f316477032f50615a445d3f40203fe8b895ebc07`, native SHA-256
`20b950cb52a12376799162af1b05242a597d47c69f2cd91304166fa1a068932b`.
The native M2 match used 192 independent reversed-color families,
384 games at 10+0.1, one search worker and pondering off.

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
[Full qualification evidence and exact identities](../../../../docs/STAGE_6.md#independent-held-out-decision)

Earlier independent samples remain separate. Stage 4B's H5 candidate
scored 78.39% across 192 games against original v1.0 and 80.47% across
256 games against the Stage 4 engine. The integrated Stage 5 RC scored
80.47% across 64 separate games against original v1.0.
[Stage 4B results](../../../../docs/STAGE_4B.md) · [Stage 5 prequalification](../v2-stage-5/INTEGRATED.md)

## Runtime and platform coverage

The native M2 clock prefixes covered 3+2 and 5+0.05, both colors and
both ponder settings, with independent legality checks and zero flags.
The 80 ms + 5 ms profile is outside the qualified envelope. The
sustained soak passed process, memory, idle and lifecycle observations.
Its unloaded ping and stop p99 were 77.01 ms and 72.31 ms, above the
50 ms target. That result currently blocks the release gate.
[Native checks and limitations](../../../../docs/STAGE_6.md#sustained-native-runtime-disposition)

The RC builds with CGO disabled for macOS, Linux and Windows on ARM64
and AMD64. Native runtime coverage is Darwin ARM64. Native testing on
the other five targets, including Raspberry Pi and Windows, remains
pending separate authorization. Release archives will include the
platform executable and both license notices. Asset hashes and a build
manifest accompany the qualified version-only build.
[Distribution and publication handoff](RUNBOOK.md#packaging-and-publication-handoff-after-qualification)
