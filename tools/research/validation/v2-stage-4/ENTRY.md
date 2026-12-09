# Stage 4 entry and evaluation audit

GitHub and remote main agree on the Stage 3 merge commit
`384f677f2c0d326684623fb3c4309fbe0f81da78` (tree
`19453aabfb8abbc96e7c6873c97ee10a6ab17dd2`). Stage 3's trial was rejected
and main contains the accepted handoff and controlled evidence. Branch
`development/v2-stage-4` starts at that merge.
[PR #46](https://github.com/philyawj/Pandafish/pull/46) ·
[Stage 3 handoff](../../../../docs/STAGE_3.md) ·
[Exact owner prompt](../../../../PROMPTS.md#stage-4--evaluation-improvements)

The historical production and Go runner bytes rebuild from clean archives
of the merge and the accepted Stage 2 commit `42a03a6da2531107ca3f3cde72e05b3e22733491`
(tree `a81d1a16f726bb7f1d1169cf1c60e43f9920981f`). Go 1.25.0
darwin/arm64, `CGO_ENABLED=0 go build -trimpath -buildvcs=false`, built
the root engine and `./tools/benchmark`. A clean build from the original
v1.0 tag `27a34937c2aaee23d6e22bf60cee9b0075c16ad6` (tree
`b1b48f472558fa5c929febc2004f67529d124ca1`) reproduces the Stage 3 copy of
the original reference. The [build receipts](entry-builds.txt) list
the four artifact identities and pinned Stockfish checksum.

## Diagnostic boundaries

The current engine counts material at 100/300/300/500/900 cp and adds a
precomputed piece-square table. Pawns receive central space and relative
advancement, knights and bishops centralization, rooks a seventh-rank
bonus, and queens modest centralization. The king alone tapers between
shelter by coordinates and central activity. Phase uses 1/1/2/4 for
knight/bishop/rook/queen, capped at 24. Static evaluation walks 12
bitboards, caches integer placement tables, allocates no move list,
and holds no incremental evaluation state. Geometry-dependent terms
for pawn corridors, live mobility or actual king shelter are absent.
[Evaluator](../../../../evaluation.go) ·
[Tables](../../../../evaluation_kernel.go) ·
[Engine guide](../../../../docs/ENGINE.md)

Quiescence uses static evaluation for stand-pat and at its safety limit.
A changed score can alter cutoffs, searched nodes, TT contents, later
ordering and completed depth under equal time. A search that proves a
mate or draw returns the corresponding terminal score. A lower timed
node count from a candidate can reflect throughput, pruning or both.
An unexplored quiet check, a move that emerges only at a deeper iteration,
an emergency fallback and a late UCI reply are distinct from static
misvaluation. The v0.22 live review found 24 selected substantial choice
errors surviving a fivefold reference-budget check, including king
exposure and restricted activity. Those historical observations motivate
diagnosis without attributing every error to the evaluator.
[Search](../../../../search.go) ·
[Historical live review](../../../benchmark/live/v0.22-campaign-review-20261120/README.md)

| Priority | Failure class and mechanism | Expected benefit and costs |
| --- | --- | --- |
| 1 | Same relative rank and material can hide a clear pawn corridor. Isolate front passers with a small endgame-weighted bonus. Previous bundled doubled/isolated/passed model reached 150 cp and worsened short-budget decisions. | Medium benefit, low kernel and implementation cost, low state risk, moderate conversion and match validation cost. |
| 2 | Equal piece-square credit for a piece behind a pawn wall and a piece with usable destinations. Test pawn-safe minor mobility without rook/queen rays or generated legal lists. Historical phase-only maps could not see a wall and failed the independent choice gate. | Medium to high benefit, low to moderate runtime and implementation cost using existing geometry, moderate pin/tactical risk and match validation cost. |
| 3 | Position-only shelter cannot see open king files or attackers. Current queen-contact mechanism handles one proved tactical subset. Historical broad king maps failed or had adverse results. | Uncertain incremental benefit, higher runtime and tactical attribution costs. Defer absent a stronger isolated rationale. |

Pandamizu's higher scores are independent evidence in its own engine.
S4-P1 (structure bundle) crossed sequentially at 60.12% on 121 pairs
after 63.28% screening. S4B-M1 (all nonpawn mobile pieces) crossed at
71.21% on 66 pairs after 60.16% screening, with 21.9% lower median screen
NPS. Those confirmations used different parents and sequential stopping.
S4C-K1 coordinated king pressure finished 50.00% at its 255-pair cap.
Later central-space and reply-preference studies reached quality or
activation limits. The original evidence is preserved with its gates.
[Pinned Pandamizu experiments](https://github.com/philyawj/Pandamizu/blob/1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe/docs/EXPERIMENTS.md) ·
[Pandafish pawn failure](../../../benchmark/research/v0.23-pawn-structure/README.md) ·
[Pandafish phase activity failure](../../../benchmark/research/v0.23-phase-activity/README.md)

The diagnostic trajectory is the Stage 3 frozen historical set, comprising
20 games from ten earlier openings. Its 1,145 selected roots and synthetic
witnesses serve development only. Stage 4 uses its own assigned screen and
confirmation files for competitive starts. Stage 6 remains sealed.
[Historical root identities](../v2-stage-3/opportunity/entry.json) ·
[Stage 2 allocation](../../../../docs/STAGE_2.md#opening-allocations-and-final-commitment)
