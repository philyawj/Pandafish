# Stage 4B prospective protocol

GitHub reports PRs #44, #45, #46 and #47 in the first-parent history of
main. The checked-out main, remote main and PR #47 merge share commit
`9d569796010e3b19b243746521403bf8c4850af9` and tree
`01cf6ba567b5f1ef34544ea1373ba9dddef9a9f8`. The stage branch starts
there. The entry engine and native runner reproduce Stage 2 artifacts,
and the original reference is the published v1.0 build from
`27a34937c2aaee23d6e22bf60cee9b0075c16ad6`.
[Stage 4 merge](https://github.com/philyawj/Pandafish/pull/47) ·
[Resource reallocation](../../../../PANDAFISH_V2_ROADMAP.md#stage-4b-reallocation)

## Samples and decisions

Exploration uses fresh 32-family samples with both colors at qualified
5+0.05, with 10+0.1 available for predeclared time-sensitive follow-up.
Use Stage 3 screen rows 1–96, then Stage 4 screen rows 65–96. Stage 3
confirmation rows 1–32 are assigned to one prospective development
follow-up, with the other 96 reserved for a direct v1.0 comparison.
Stage 4's 128 untouched confirmation families are reserved for primary
confirmation against the Stage 4 entry engine. No Stage 5 or Stage 6
family is used. A new allocation needs the existing licensed ancestry
and overlap audit before use.

With correctness, full independent replay and clock/RSS evidence,
advance a screen at 55% or higher into the pool of provisional stacking
and primary confirmation candidates. Scores from 50% through below 55%
can justify the separately allocated fresh follow-up or a materially
changed package on a new development block when a predeclared diagnostic
supports the mechanism. Below 50%, retire the tested version, with a
material redesign eligible on fresh families if adverse evidence offers
a specific correction. Stronger provisional stacks may receive a separate
screen. Candidate selection considers the measured opportunity, development
score, regressions, depth at equal time and cost. Development decisions do
not claim strength at a statistical confidence level.

Freeze one primary candidate after exploration and before primary
confirmation. Use 128 pairs at 10+0.1 against the Stage 4 entry engine.
Promotion requires an observed score >=55%, paired two-sided 95% lower
bound >50%, complete replay, correctness, no unexplained faults or forced
exits, positive clock margin, complete sampled RSS and peak <=64 MiB.
The primary claim concerns one frozen candidate and comparison. Only
after primary success, test the same candidate against v1.0 on the separate
96-pair 10+0.1 sample under the same statistical and reliability gate.
This fixed sequence controls multiplicity at the nominal level. Keep both
samples separate. A failed primary does not trigger another test of the
same claim. A second promotion attempt would need a prospectively allocated
independent sample and multiplicity control that includes the first look.
No screen, calibration or confirmation is extended based on its outcomes.

Play in two qualified shards, assigned by alternating blocks of two
families, with seeded within-shard order, fresh engine processes,
`GOMAXPROCS=1`, no ponder, strict clocks, 500 ms RSS sampling and
`caffeinate -i`. Check AC, Low Power Mode, thermal signals and competing
work before each run. Preserve manifests, chronological starts, attempts,
pair bins, independent Stockfish replay and original interruption records.
Use the qualified runner's resume procedure if an interruption occurs.

## Resource reservations

Five 64-game development samples charge 640 starts including replay.
Primary confirmation charges 512 starts and the direct v1.0 comparison
384 starts. This leaves 264 starts for test fixtures, recovery and other
validation under the 1,800 ceiling. Reserve 5.0 host-hours and 10.0
CPU-hours for the two independent comparisons and completion checks.
Reserve 1.0 host-hour and 2.0 CPU-hours for recovery. The remaining
4.0 host-hours and 8.0 CPU-hours cover development play and diagnostics.
An interrupted job retains all charges to date. Development work may be
reallocated within its reservation according to measured throughput and
the remaining budgets. Record actual CPU, host time and starts separately.
