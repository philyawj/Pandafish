# Pandafish v2 Stage 5 handoff

The mandatory Stage 5 gates passed. The frozen candidate retains H5's
playing policy and adds qualified, default-disabled UCI pondering.
Stage 6 final qualification needs separate owner authorization.
[Prospective protocol](../tools/research/validation/v2-stage-5/PLAN.md)

## Entry and exact candidate

PR #48 and remote main matched at the accepted Stage 4B merge
`3a782c8a330ea1ed9f32daae6642daff50a41abb`. Clean Go 1.25.0
builds reproduced H5 `4257dbbc06f85cd9400d5f6f151f85f1c12f5633`,
original Pandafish v1.0 and the qualified runner.
[Exact owner authorization](../PROMPTS.md#pandafish-v20--stage-5-integrated-strength-development-genuine-pondering-and-release-candidate-qualification)
· [Frozen entry](../tools/research/validation/v2-stage-5/ENTRY.md)

The candidate playing commit is
`f316477032f50615a445d3f40203fe8b895ebc07`, tree
`a732e30e42d0a84b366e8bdb8e8e7a993df43fb9`, and backend tree
`193413bc24472ec97184d05c49efa98117f7dc6b`. Its Darwin ARM64 SHA-256
is `20b950cb52a12376799162af1b05242a597d47c69f2cd91304166fa1a068932b` and
Linux ARM64 SHA-256 is
`07e36c3fe255b4c1c36704799967da72cafccc39db2486bc864e00c3d5ed521b`.
Clean exports reproduce both. The engine advertises
`Pandafish v2.0-rc1` and `Ponder=false` and uses one search worker.
[Build commands, runner pin and defaults](../tools/research/validation/v2-stage-5/CANDIDATE.md)

## Pondering and ordinary search

The hit event preserves one worker, root order, accumulated nodes and
the last completed result. It starts ordinary time at command receipt.
Completed-line replies are reapplied and checked against the game and
its history. Pre-hit stops drain one applicable result. Replacement and
teardown cancel and join the worker. A parked worker waits on a channel.

Controlled clocks covered 0–10 ms for both colors, with and without
increment. Normal and race fixtures passed 1,000 seeded command
sequences each. The native 3+2 and 5+0.05 lanes passed both colors
with pondering on and off. The largest measured ping or stop was
14.84 ms across the accepted traced and untraced lanes. Idle and
parked sampling used zero measurable CPU. The historical 80 ms +
5 ms lane remains outside qualification.

The actual pinned offline lichess-bot client passed the first-turn
exception, hit, miss, clock propagation, reconnect and teardown.
The trace shows generation 3 advancing from 1,024 nodes at depth 2
to 408,542 nodes at depth 7. All fixture plies independently replayed.
Ordinary UCI signatures matched H5. Three alternating 1,145-position
warm batches matched moves, scores, completed depths and nodes,
with a median search-time ratio of 1.010.
[Pondering proof, latency, clock and client records](../tools/research/validation/v2-stage-5/PONDER.md)
· [Ordinary work report](../tools/research/validation/v2-stage-5/warm/report.json)

## Strength decisions

| Comparison | Games | W/D/L | Score | Paired 95% interval |
| --- | ---: | --- | ---: | ---: |
| Guarded null versus H5, 10+0.1 | 64 | 21/17/26 | 46.09% | 39.06%–53.13% |
| Root scouts versus H5 screen, 5+0.05 | 64 | 30/13/21 | 57.03% | 46.09%–67.97% |
| Root scouts versus H5 independent, 10+0.1 | 256 | 100/61/95 | 50.98% | 45.51%–56.45% |
| Integrated candidate versus original v1.0, 10+0.1 | 64 | 50/3/11 | 80.47% | 71.09%–89.06% |
| Integrated candidate versus Pandatran v1.0, 10+0.1 | 32 | 8/5/19 | 32.81% | 18.75%–46.88% |
| Integrated candidate versus Pandamizu v1.0, 10+0.1 | 32 | 4/4/24 | 18.75% | 0%–52.70% |

Both experimental search changes remain outside production. Every
counted game independently replayed, with zero engine faults. Two
host interruptions during the S2 confirmation preserved the original
manifests and complete pairs, charging six superseded starts. The
integrated sample used the separate 32-family allocation and passed
its prospective qualification rule.
[Experiments and rejected sources](../tools/research/validation/v2-stage-5/STRENGTH.md)
· [Integrated decision](../tools/research/validation/v2-stage-5/INTEGRATED.md)
· [Descriptive direct comparisons](../tools/research/validation/v2-stage-5/TRANSFERS.md)

## Resources and openings

| Debit | CPU-hours | Benchmark host-hours | Charged starts |
| --- | ---: | ---: | ---: |
| Stage 5 | 3.820 | 2.150 | 1,174 |
| Project through Stage 5 | 10.643 | 6.162 | 3,658 |

Stage 5 charged 518 competitive launches, 512 independent replays
and a conservative allowance of 144 fixture starts. The six
superseded launches are included. Concurrent resume slots count
once for occupied host time. Idle holds stay outside that total.

The two screens consumed rows 1–64 of the Stage 5 development allocation.
The last 32 development families remain unused. The independent S2
sample consumed all 128 Stage 5 confirmation families. The separate
integrated allocation and the two optional transfer halves consumed
their 32 families each. The original ancestry and overlap audit covers
all these allocations. The project remains inside all original ceilings.
[Stage ledger](../tools/research/validation/v2-stage-5/ledger.json)
· [Cumulative ledger](../tools/research/validation/v2-stage-5/cumulative-ledger.json)
· [Opening allocation record](../tools/research/validation/v2-stage-2/openings/opening-audit.json)

## Verification and Stage 6

Both Go modules passed normal, race and vet checks. Independent
verification covered 596 rules vectors, pinned Stockfish rules and
game replay, UCI, search lifecycle and tournament recovery. Pure-Go
builds succeeded for all six distribution targets. Native execution
coverage is M2 Darwin ARM64. Native Pi and other target runtime
checks remain separate from cross-build coverage.
[Closing receipts](../tools/research/validation/v2-stage-5/closed-checks)
· [Evidence and provenance audit](../tools/research/validation/v2-stage-5/audit-final.json)

All 192 Stage 6 final families remain sealed and unplayed. The ciphertext
SHA-256 is `586da557c45c548d95638102dc5519efbe8f1a63625199872bcf2f8c2eb6c9f1`.
The campaign model projects 2.75 occupied host-hours and 5.17 aggregate
CPU-hours including recovery, within the 4.5/9-hour campaign reserve.
The 960-start campaign reservation includes launches and independent
replays. Another 240 starts, 1.5 host-hours and 3 CPU-hours remain
reserved for Stage 6 runtime verification. The final sample and
statistical gate remain unchanged.
[Stage 6 launch, replay and recovery commands](../tools/research/validation/v2-stage-5/RUNBOOK.md#stage-6-handoff-procedure)
· [Capacity forecast](../tools/research/validation/v2-stage-5/stage6-forecast.json)
