# H1 · tapered front passed pawns

Preregistered before implementation on the Stage 4 branch from
`384f677f2c0d326684623fb3c4309fbe0f81da78`. The playing parent is frozen
Stage 2 source `42a03a6da2531107ca3f3cde72e05b3e22733491` and native
binary `1ec9c9d3d648f80d57e150ab11abdd51843091e89588c052e1e85099c0422725`.

Pawn placement pays for relative rank regardless of an opposing pawn's
ability to intercept. Endgames can expose that blind spot at the same
material, rank and depth. The developmental diagnosis uses deliberately
matched pawn corridors, the existing historical warm cohort and pinned
Stockfish 19 probes. Tactical disagreements and changes that disappear as
depth increases are recorded separately. H1 tests only the front passer on
each file. Pandafish's older v0.23 trial bundled broad isolation and
doubling penalties with a substantially larger passer schedule, reaching
150 cp and 57.881 cp mean short-budget reference loss versus 45.706 cp.
H1 removes that coupling and reduces the highest bonus to 60 cp. Pandamizu
provides independent motivation for pawn structure, on a different search
parent and sequential confirmation procedure.

For relative ranks 1 through 8, the scores in cp are
`0/0/0/4/8/16/28/0` at phase 24 and `0/0/4/10/20/36/60/0` at phase 0.
Interpolate the signed White-minus-Black total once, with integer
truncation and the existing 24-point material phase. A passed pawn has no
enemy pawn strictly ahead on its own or neighboring files and no friendly
pawn strictly ahead on its file. Use the existing board masks without
cache or incremental state. Non-pawn blockades, king races and pins are
adverse cases for geometric passers. Search retains responsibility for
legality, tactical conversion and terminal outcomes. Pinned enemy pawns
still obstruct the geometric corridor. No bonuses on the first or last
rank, and no change in the material or mate scale.

Require mailbox parity on legal and mirror trajectories, phase and
promotion endpoints, tactical/terminal and UCI regressions, no board
mutation, and no new per-static-call heap allocations. Development controls
cover actual movement, occupied promotion lanes, color switches, pins,
doubled rear pawns and equal-rank obstructed pawns. Record frequency,
distribution, fixed-depth and timed decisions, allocations and NPS.
Meaningful screen activation requires a nonzero term on at least 10% of
historical warm roots and at least one matched diagnostic class with a
directionally appropriate distinction. Use three alternating fixed-depth
warm batches at depth five. Review a median NPS loss above 15% as a cost
failure, avoiding a gate based on raw elapsed when the tree changes.
A reference loss can diagnose individual cases, with the isolated
strength decision assigned to the fixed competitive samples.

Screen on Stage 4 rows 1–32 in file order, 64 games, two qualified slots,
5+0.05, seed base 20261208041. Advance at score >=53%, complete independent
replay, no unexplained faults or forced exits, and complete resource
records. If eligible, confirm on the separate 128-family Stage 4
confirmation allocation, 256 games, two slots, 10+0.1, seed base
20261208049. Require score >=55%, paired two-sided 95% lower bound above
50%, complete replay and the same reliability checks. No interim
decision, sample extension, pooling or coefficient retry. Both slots
preserve per-shard resume chains. Reserve 0.7 host-hours / 1.4 CPU-hours
and 80 starts for the screen, 3 host-hours / 6 CPU-hours and 288 starts
for confirmation including replay and recovery, shared with any other
screen winner, and 0.25 host-hours / 0.5 CPU-hours for H1 diagnostics.
Stage ceilings and the Stage 6 reserve govern all dispatch.
