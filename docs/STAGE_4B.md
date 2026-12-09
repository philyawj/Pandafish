# Pandafish v2 Stage 4B handoff

**Stage 4B passed and is at the owner review gate.** The independently
qualified H5 playing engine scored **78.39% against original Pandafish
v1.0** and **80.47% against the Stage 4 entry engine** at 10+0.1.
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

The five screens completed and independently replayed all 320 counted
games with zero engine faults. Pandatran and Pandamizu supplied pinned
reference decision probes on development losses. Their matches against
original v1.0 in their own projects remain comparative context.
[H1](../tools/research/validation/v2-stage-4b/H1_DECISION.md) ·
[H2](../tools/research/validation/v2-stage-4b/H2_DECISION.md) ·
[H3](../tools/research/validation/v2-stage-4b/H3_DECISION.md) ·
[H4](../tools/research/validation/v2-stage-4b/H4_DECISION.md) ·
[H5](../tools/research/validation/v2-stage-4b/H5_DECISION.md) ·
[H6](../tools/research/validation/v2-stage-4b/H6_DECISION.md)

## Host conditions and recovery

macOS media analysis delayed dispatch after H4 and interrupted the H5
screen after 22 completed pairs. The original two journals resumed on a
quiet host and finished with 68 charged launches, including four
superseded attempts. A verified media workload interruption during the
primary preserved its first 51 completed pairs. The original journals
resumed after ten minutes, and all 128 expected pairs finished and
independently replayed. One later brief Spotlight spike cleared on a
recheck. Its completed pair remains in the fixed sample. Sustained media
activity also interrupted the direct comparison at 95 completed pairs.
The original slot 1 journal resumed and completed its last pair. The two
superseded launches remain charged.
[Measurement and recovery](../tools/research/validation/v2-stage-4b/RUNBOOK.md) ·
[H5 interruption](../tools/research/validation/v2-stage-4b/H5_RECOVERY.md) ·
[Independent plans](../tools/research/validation/v2-stage-4b/CONFIRMATION.md) ·
[Primary interruption](../tools/research/validation/v2-stage-4b/PRIMARY_RECOVERY.md) ·
[Direct interruption](../tools/research/validation/v2-stage-4b/DIRECT_RECOVERY.md)

## Independent competitive results

Both fixed samples used fresh and disjoint color-swapped families, the
same H5 candidate, the qualified two-slot M2 and 10+0.1 clocks. Both
passed the preregistered 55% observed and paired lower bound above 50%
gate in the fixed sequence. All 448 games independently replayed with
zero engine faults or forced exits.

| Opponent | Pairs | Win/draw/loss | H5 score | Paired 95% interval | Pair bins |
| --- | ---: | --- | ---: | --- | --- |
| Stage 4 entry | 128 | 190/32/34 | 80.47% | 75.59%–85.16% | 6/4/19/26/73 |
| Original Pandafish v1.0 | 96 | 134/33/25 | 78.39% | 72.92%–83.59% | 2/6/18/21/49 |

The direct result demonstrates a substantial improvement over original
v1.0 at equal time. The lower bound exceeds 70% on the qualified M2
profile. Other clocks, platforms and opponents still need their own
evidence. These results fulfill the Stage 4B strength objective.
[Primary decision](../tools/research/validation/v2-stage-4b/PRIMARY_DECISION.md) ·
[Direct decision](../tools/research/validation/v2-stage-4b/DIRECT_DECISION.md)

## Accepted playing baseline

The retained changes are H1 quiet cutoff history with guarded quiet
reductions and H2 contextual tapered evaluation. H3, H4 and H6 playing
changes remain archived as experiments. The tested Darwin ARM64 binary is
`81b8495fd5a31a3bd70606bbe8a8171e2002a61318cbb3313e8c40ecda99019b`.
The source baseline is `4257dbbc06f85cd9400d5f6f151f85f1c12f5633`, tree
`99367ce91db1f687c32e53a6891187a00ceddc7c`, with the exact Go rules tree
`193413bc24472ec97184d05c49efa98117f7dc6b`. The Linux ARM64 cross-build
SHA-256 is `8078347b3be1c6c3f4bc26c383fb84f18e29b0f65a5f807f57803d3c7ef7d7a8`.
The branch head retains the exact playing sources.
[Closing identity checks](../tools/research/validation/v2-stage-4b/closing-identities.txt) ·
[Engine architecture](ENGINE.md#independently-qualified-stage-4b-playing-baseline)

## Correctness and reproducibility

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
and tested engine bytes were unchanged. The closing evidence audit
passed 73 inventories and 7,752 entries, including the Stage 4B inventory.
The optional v0.19 external attachment is outside that audit.
[Initial root checks](../tools/research/validation/v2-stage-4b/stack-validation/root-normal-initial.txt) ·
[Document provenance](../tools/research/validation/v2-stage-4b/document-map-transition.json) ·
[Evidence audit](../tools/research/validation/v2-stage-4b/audit-final.json)

## Resource consumption

The four isolated screens and validation checkpoint charged 608 starts,
including 256 launches, 256 replays and a 96-start fixture allowance.
The conservative debit was 1.274 CPU-hours and 0.774 occupied host-hours.
The H5 screen brought the charge to 740 starts. Through primary
confirmation, Stage 4B charged 1,255 starts, 3.585 CPU-hours and 2.091
occupied host-hours.
[Screen checkpoint](../tools/research/validation/v2-stage-4b/checkpoint-ledger.json) ·
[Primary checkpoint](../tools/research/validation/v2-stage-4b/primary-ledger.json)

| Charge | Stage 4B total | Ceiling | Remaining |
| --- | ---: | ---: | ---: |
| Aggregate CPU-hours | 5.012 | 20 | 14.988 |
| Occupied benchmark host-hours | 2.913 | 10 | 7.087 |
| Charged starts | 1,641 | 1,800 | 159 |

The total covers 777 competitive launches, 768 independent replays and
96 fixture starts. Nine launches were superseded after verified host
interruptions. All seven competitive samples contributed 768 counted
games and zero engine faults. Idle hold periods fall outside occupied
benchmark time. Cumulative project debit through Stage 4B is 6.823
CPU-hours, 4.012 occupied host-hours and 2,484 charged starts.
[Final Stage 4B ledger](../tools/research/validation/v2-stage-4b/ledger.json) ·
[Stage 2 debit](STAGE_2.md) · [Stage 3 and 4 debits](../PANDAFISH_V2_ROADMAP.md#stage-4b-reallocation)

## Opening identity

The Stage 2 ancestry and overlap audit applies to the unchanged
licensed allocations. Stage 4B uses only the assigned slices of
these files. No new opening source was required.

| Input | Stage 4B assignment | SHA-256 |
| --- | --- | --- |
| Stage 3 screens | H1 rows 1–32, H2 rows 33–64, H3 rows 65–96 | `fc03eda0bd9e9a9e301bdb444a2df96cb59c0c97d3cb38bbe8d408e03ea721ff` |
| Stage 4 screens | H4 rows 65–96, with rows 1–64 previously consumed | `8374b7168068c740bf8e90c28c6debb967764b294eb9c606f0aa2cb5933b7b96` |
| Stage 3 confirmation | H5 development rows 1–32 and direct v1.0 rows 33–128 | `0e5d5e91a5a6eb8333c51366bfdcd9e01812ea35d7bb7fdc247b73c4233f4527` |
| Stage 4 confirmation | Independent primary rows 1–128 | `6034b16b998f09d38bd4eb18abed7458502c12b04b7f8acd33e2939296bc28e5` |
| Stage 6 ciphertext | Sealed | `586da557c45c548d95638102dc5519efbe8f1a63625199872bcf2f8c2eb6c9f1` |

Stage 5 families remain unconsumed. The Stage 6 ciphertext matches
its original commitment and the schedule stays sealed.
[Stage 2 allocation and commitment](STAGE_2.md#opening-allocations-and-final-commitment)

## Remaining research and Stage 5 entry

The campaign closes after two substantial independent results and six
substantive hypotheses. The remaining 159 starts could cover a small
development screen with replay. They cannot fund another independent
qualification at the scale needed to change the accepted baseline. The
remaining fresh families for this stage are exhausted. More exploratory
play would require a newly audited allocation and would offer lower
expected value than preserving the proven engine for integration.

The next discriminating strength test would compare a guarded null probe
directly against the qualified H5 parent at a clock that exercises its
depth-seven activation. The H4 screen cannot estimate the marginal effect
of null probes. Its source and run instructions remain available. A
root-only scout ablation could isolate the useful cold-work result from
the deeper TT policy. H6's exact-equivalent traversal and its timing miss
remain available in branch history. They do not alter the qualified stack.
[Null decisions](../tools/research/validation/v2-stage-4b/H4_DECISION.md) ·
[Root and TT decisions](../tools/research/validation/v2-stage-4b/H3_DECISION.md) ·
[Exact-work decisions](../tools/research/validation/v2-stage-4b/H6_DECISION.md)

Conversion remains a diagnostic priority. The played-loss probes include
a large rook-ending evaluation gap and an advantageous position that
ultimately lost. A wholesale rules or state rewrite has weak support from
the measured warm paths. Incremental pawn features or legality queries
would need a separately measured bottleneck and transition parity. The
Stockfish probes also preserve adverse H5 choices despite its positive
match record. Pandatran and Pandamizu position probes are descriptive.
[Comparative diagnosis](../tools/research/validation/v2-stage-4b/RESEARCH.md) ·
[Integrated adverse evidence](../tools/research/validation/v2-stage-4b/H5.md#production-path-diagnostics)

After owner review, merge and separate Stage 5 authorization, start from
the frozen H5 playing source. Preserve the Stage 2 worker and controller
ownership boundaries. Independently qualify genuine default-disabled UCI
pondering, including 3+2, low-clock, idle/shared-host, and credential-free
client checks with ordinary search as the control. Use Stage 5's own
development-only families for its integrated prequalification and freeze
the exact release candidate and defaults. The final qualification remains
reserved for Stage 6.
[Stage 5 gate](../PANDAFISH_V2_ROADMAP.md#5-integrated-strength-and-genuine-uci-pondering)
