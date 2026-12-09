# Pandafish v2 Stage 4B handoff

**The H5 playing baseline passed independent confirmation.**
The separate direct comparison to original v1.0 is pending.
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
| H4 | Guarded null probes on H1 | 31/13/20, 58.59%, 32 pairs at 10+0.1. Paired 95% 48.44%–68.75%. Remains a separate provisional candidate. |
| H5 | H1 with the original H2 evaluator | 48/7/9, 80.47%, 32 pairs at 10+0.1. Paired 95% 71.88%–88.28%. Selected for independent qualification. |
| H6 | Exact-equivalent H2 traversal fusion | Complete fixed-work parity and 4.57% median controlled savings, below the 5% gate. Preserved as an experiment. |

The five screens completed and independently replayed all
320 counted games with zero engine faults. Pandatran and Pandamizu supplied pinned
reference decision probes on development losses. Their matches
against original v1.0 in their own projects remain comparative
context. Stage 4B's direct v1.0 evidence is pending.
[H1](../tools/research/validation/v2-stage-4b/H1_DECISION.md) ·
[H2](../tools/research/validation/v2-stage-4b/H2_DECISION.md) ·
[H3](../tools/research/validation/v2-stage-4b/H3_DECISION.md) ·
[H4](../tools/research/validation/v2-stage-4b/H4_DECISION.md) ·
[H5](../tools/research/validation/v2-stage-4b/H5_DECISION.md) ·
[H6](../tools/research/validation/v2-stage-4b/H6_DECISION.md)

## Recovery checkpoint

The last isolated screen consumed Stage 4 rows 65–96, completing all
128 reassigned isolated development families. H5 uses Stage 3
confirmation rows 1–32 reassigned for development. macOS media
analysis delayed dispatch after H4. The frozen H5 match began after
the quiet M2 preflight at 22:37 local time.
The renewed competing load at 22:47 prompted a graceful stop after 22
completed pairs. The original two journals resumed after the host
cleared and finished with 68 charged launches, including four
superseded attempts. The frozen H5 primary began on the separate
128-family Stage 4 confirmation allocation. The direct v1.0 lane
is conditional on primary success. A verified media workload
interruption preserved the first 51 primary pairs at 23:28.
The original journals resumed at 23:38. All 128 expected primary pairs
finished and independently replayed. The direct v1.0 dispatch is
awaiting a quiet preflight.
[Measurement and recovery](../tools/research/validation/v2-stage-4b/RUNBOOK.md) ·
[H5 interruption](../tools/research/validation/v2-stage-4b/H5_RECOVERY.md) ·
[Independent plans](../tools/research/validation/v2-stage-4b/CONFIRMATION.md) ·
[Primary interruption](../tools/research/validation/v2-stage-4b/PRIMARY_RECOVERY.md)

## Independent primary

H5 scored **80.47%** at 10+0.1 against the accepted Stage 4 engine
over 128 fresh color-swapped pairs. The paired 95% interval was
75.59%–85.16%. The predeclared gate passed, with independent replay
of all 256 counted games and zero engine faults. The 259 starts
include three superseded launches from documented host recovery.
The tested Darwin ARM64 binary is
`81b8495fd5a31a3bd70606bbe8a8171e2002a61318cbb3313e8c40ecda99019b`.
The source baseline is `4257dbbc06f85cd9400d5f6f151f85f1c12f5633`,
with the exact Go rules tree
`193413bc24472ec97184d05c49efa98117f7dc6b`. This qualification
applies to its sample, opponent, clock and hardware.
[Primary decision](../tools/research/validation/v2-stage-4b/PRIMARY_DECISION.md)

## Provisional stack verification and resources

Both Go modules passed normal, race and vet checks. The clean Darwin
ARM64 build reproduced the H5 executable byte for byte and the pure-Go
Linux ARM64 cross-build passed. An independent 596-position suite
matched legal move sets and tags, child FEN/hash, terminal status and
depth-two perft. Seven native UCI signatures and the ordinary and legacy
ponder wire checks matched the clean rebuild. The pinned Stockfish
rules suite and runner fixtures also passed.
[Stack verification](../tools/research/validation/v2-stage-4b/stack-validation)

The first full root checks found that the historical v0.19 corpus test
still used the live placement formula. The test now computes the
original labels using an explicit historical formula. The raw corpus
and tested engine bytes were unchanged. The evidence audit passed 72
inventories and 5,420 entries after updating the authorized Markdown
provenance mappings. The optional v0.19 external attachment is outside
that audit.
[Initial root checks](../tools/research/validation/v2-stage-4b/stack-validation/root-normal-initial.txt) ·
[Document provenance](../tools/research/validation/v2-stage-4b/document-map-transition.json) ·
[Evidence audit](../tools/research/validation/v2-stage-4b/stack-validation/audit-preconfirmation.json)

The four isolated screens and validation checkpoint charge 608 starts,
including 256 launches, 256 replays and a 96-start fixture allowance.
The conservative debit is 1.274 CPU-hours and 0.774 occupied host-hours.
The H5 screen adds 132 starts for a total of 740. The remaining
primary and direct samples would charge 896 launch and replay starts
before recovery, leaving 164 under the ceiling. At H4's observed
two-slot throughput, the primary and direct samples together are
projected to occupy about 1.86 hours before headroom.
[Checkpoint ledger](../tools/research/validation/v2-stage-4b/checkpoint-ledger.json)

## Opening identity

The Stage 2 ancestry and overlap audit applies to the unchanged
licensed allocations. Stage 4B uses only the assigned slices of
these files. No new opening source was required.

| Input | SHA-256 |
| --- | --- |
| Stage 3 screens | `fc03eda0bd9e9a9e301bdb444a2df96cb59c0c97d3cb38bbe8d408e03ea721ff` |
| Stage 4 screens | `8374b7168068c740bf8e90c28c6debb967764b294eb9c606f0aa2cb5933b7b96` |
| Stage 3 confirmation | `0e5d5e91a5a6eb8333c51366bfdcd9e01812ea35d7bb7fdc247b73c4233f4527` |
| Stage 4 confirmation | `6034b16b998f09d38bd4eb18abed7458502c12b04b7f8acd33e2939296bc28e5` |
| Stage 6 ciphertext | `586da557c45c548d95638102dc5519efbe8f1a63625199872bcf2f8c2eb6c9f1` |

Stage 5 families remain unconsumed. The Stage 6 ciphertext matches
its original commitment and the schedule stays sealed.
[Stage 2 allocation and commitment](STAGE_2.md#opening-allocations-and-final-commitment)
