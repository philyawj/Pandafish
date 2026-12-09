# Pandafish v2 Stage 4B handoff

**Stage 4B is in development.** The Stage 4 engine is the accepted
playing baseline. The selected source must pass independent paired
confirmation before promotion.
[Exact authorization](../PROMPTS.md#pandafish-v20--stage-4b-extended-autonomous-competitive-research-and-development) ·
[Stage protocol](../tools/research/validation/v2-stage-4b/PLAN.md)

## Entry and scope

GitHub PR #47 merged at
`9d569796010e3b19b243746521403bf8c4850af9`, which was verified against
remote `main` and contains the accepted Stage 1–4 commits.
`development/v2-stage-4b` starts there. A clean Go 1.25.0 Darwin ARM64
CGO-disabled build reproduces the Stage 4 engine and qualified runner.
The original v1.0 reference reproduces the published native binary.
The [frozen entry](../tools/research/validation/v2-stage-4b/ENTRY.md)
records source and binary identities. The original project ceilings and
the Stage 5 and 6 allocations remain unchanged.
[Merge verification](https://github.com/philyawj/Pandafish/pull/47) ·
[Resource reallocation](../PANDAFISH_V2_ROADMAP.md#stage-4b-reallocation)

## Research and decisions

The comparative source review traced search width, repetition-qualified
scores, move ordering, contextual evaluation and incremental state in
Pandamizu, Pandatran, Donna, Stockfish and classical Ethereal. Stage 4B
prioritized more informed leaf scores and lower branching factor. It
carried forward the narrow search, policy failures and cost findings
from earlier stages. Native M2 profiling found move generation to be
the largest measured subroutine opportunity, with static evaluation
about 7% of sampled CPU. The fresh TT dominates the cold allocation
profile and is reused in ordinary games. Fixed-depth, independent
reference and played-loss records inform the ranked agenda.
[Research findings and sources](../tools/research/validation/v2-stage-4b/RESEARCH.md)

| Trial | Scope | Outcome |
| --- | --- | --- |
| H1 | Search-local quiet cutoff history with guarded quiet reductions | 30/14/20, 57.81%, 32 pairs at 5+0.05. Paired 95% 47.66%–67.97%. Advances to provisional integration. |
| H2 | Contextual tapered material, placement, pawn structure, mobility, rook and king terms | 37/12/15, 67.19%, 32 pairs at 5+0.05. Paired 95% 55.47%–78.13%. Advances to provisional integration. |
| H3 | Root scouts with bounded deeper TT reuse | 25/15/24, 50.78%, 32 pairs at 5+0.05. Paired 95% 41.41%–59.38%. Inconclusive. |
| H4 | Guarded null probes on H1 | Depth-seven diagnostics saved 22.14% of nodes. The 10+0.1 screen is in progress. |
| H5 | Provisional integration | H1 plus the original H2 evaluator has passed focused checks. The final development configuration depends on the H4 decision. |
| H6 | Exact-equivalent H2 traversal fusion | Complete fixed-work parity and 4.57% median controlled savings, below the 5% gate. Preserved as an experiment. |

The first three screens completed and independently replayed all
192 games with zero faults. Pandatran and Pandamizu supplied pinned
reference decision probes on development losses. Their matches
against original v1.0 in their own projects remain comparative
context. Stage 4B's direct v1.0 evidence is pending.
[H1](../tools/research/validation/v2-stage-4b/H1_DECISION.md) ·
[H2](../tools/research/validation/v2-stage-4b/H2_DECISION.md) ·
[H3](../tools/research/validation/v2-stage-4b/H3_DECISION.md) ·
[H4](../tools/research/validation/v2-stage-4b/H4.md) ·
[H5](../tools/research/validation/v2-stage-4b/H5.md) ·
[H6](../tools/research/validation/v2-stage-4b/H6_DECISION.md)

## Recovery checkpoint

The H4 two-slot job uses the frozen `h4-screen-plan.json` and starts
from Stage 4's unused screen rows 65–96. Continue with that manifest
if the host or process is interrupted. Its deeper UCI probes used
`session_depth_test.go` through a Go overlay over `tools/research`.
The integrated development block and two independent qualification
samples remain available as assigned in the protocol.
[Measurement and recovery](../tools/research/validation/v2-stage-4b/RUNBOOK.md)
