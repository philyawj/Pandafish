# Pandafish v2 Stage 4 handoff

**Stage 4 gate passed with the unchanged entry engine.** Two isolated
evaluation changes passed their development checks and missed the 53%
screen. Both 64-game samples completed and independently replayed.
The owner review is pending.
[Research entry](../tools/research/validation/v2-stage-4/ENTRY.md) ·
[Exact owner prompt](../PROMPTS.md#stage-4--evaluation-improvements)

## Frozen identities

The branch starts at verified remote main `384f677f2c0d326684623fb3c4309fbe0f81da78`,
the Stage 3 merge. Clean Go 1.25.0 Darwin ARM64 builds with
`CGO_ENABLED=0 -trimpath -buildvcs=false` verified the source and
reproduced the following bytes.

| Artifact | Source commit | Native executable SHA-256 |
| --- | --- | --- |
| Entry and accepted engine | `42a03a6da2531107ca3f3cde72e05b3e22733491` | `1ec9c9d3d648f80d57e150ab11abdd51843091e89588c052e1e85099c0422725` |
| Qualified Go runner | `42a03a6da2531107ca3f3cde72e05b3e22733491` | `4b873764d1536963031fc17094fb2afd57c044aacf455d1f1a56e8e1556b4853` |
| Original v1.0 reference | `27a34937c2aaee23d6e22bf60cee9b0075c16ad6` | `085346c77e8d4e0040a9002e4182714a9ff3cab950b6ed4e88b654ffa01624e3` |
| H1 passed-pawn trial | `d223ba4ddd64d2340c1b9f48a21f3f815d6d7ca9` | `c1cf9473a86d968de8d28763d014d3a3bf2a8cc12cacd09e0f9fc9f61ab18400` |
| H2 minor-mobility trial | `509387ebee99a1672671d60f7835afc41b2089a3` | `a7aadc7c28a42415f11ca6776b9d81ffcfe96d2a741dc713db9d849938753701` |

[Merged Stage 3 PR](https://github.com/philyawj/Pandafish/pull/46) ·
[Entry build record](../tools/research/validation/v2-stage-4/entry-builds.txt) ·
[Final build record](../tools/research/validation/v2-stage-4/final-validation/builds.txt)

## Evaluation findings

The accepted engine evaluates material at 100/300/300/500/900 cp and uses
piece-square preferences, including king interpolation across 24 phase
points. Coordinate-only terms can miss the difference between a clear
pawn corridor and an obstructed one, or between a clear diagonal and a
friendly pawn wall. The historical quiet-activity witness switched root
moves as depth increased under both engines. It illustrates the limits of
attributing a live choice error to evaluation without controlling history
and completed depth.

| Trial | Scale and behavior | Development and overhead |
| --- | --- | --- |
| H1, front passed pawns | Relative-rank bonus up to 28 cp at full phase and 60 cp in the endgame. Opposing pawns ahead on the same or neighboring file obstruct the corridor. | Active on 427/1,145 historical roots. Static cost +3.21 ns, warm NPS −0.87%, nodes +1.34%. Nine legal reference controls had equal mean loss. |
| H2, pawn-safe minor mobility | Knights 3→2 cp per destination from middlegame to endgame, bishops 3 cp throughout. Friendly occupancy and enemy pawn control exclude destinations. Rays and pins have distinct geometric and legal meanings. | Active on 811/1,145 roots. Static cost +21.35 ns, warm NPS −5.48%, nodes +2.06%. Seven finite reference cases had 12.43→6.29 cp mean loss, driven by one historical witness. |

Both terms passed the independent mailbox checks, phase, color and rank
controls, board-state preservation and targeted tactical tests. The static
batches had zero bytes and allocations per call. H1's first referee input
contained an illegal synthetic FEN. H2's initial hand-written bishop-wall
expectations counted an extra square. Both original attempts and the
corrected controls are preserved. The macOS media workload blocked the
initial H2 preflight and subsided before qualified measurements. Changes
to tree size and elapsed time are distinct from gain in equal-clock play.
[H1 diagnostics](../tools/research/validation/v2-stage-4/H1_DIAGNOSTICS.md) ·
[H2 diagnostics](../tools/research/validation/v2-stage-4/H2_DIAGNOSTICS.md)

## Competitive decisions

Both screens used the Stage 2 two-slot 5+0.05 profile, with 32 fresh
reversed-color pairs each. Pondering was disabled. Bins are in order
0%, 25%, 50%, 75%, 100% pair score. The intervals use the predeclared exact
pair percentile method.

| Trial | W–D–L | Score | Pair bins | Paired 95% interval | Disposition |
| --- | --- | ---: | --- | --- | --- |
| H1 versus entry | 26–15–23 | 52.34% | 3/5/14/6/4 | 42.97%–61.72% | Screen failed |
| H2 versus entry | 28–9–27 | 50.78% | 6/3/12/6/5 | 39.84%–61.72% | Screen failed |

All 128 games passed independent replay, with zero faults, exclusions and
forced exits. Minimum clock margin was 496.43 ms and peak sampled RSS was
17.78 MiB with complete game coverage. The two samples were kept separate.
Neither candidate advanced to independent confirmation. The integrated
comparison was inapplicable. Both misses retain material
uncertainty around even play, so they do not rule out smaller effects or
different mechanisms.
[H1 decision](../tools/research/validation/v2-stage-4/H1_DECISION.md) ·
[H2 decision](../tools/research/validation/v2-stage-4/H2_DECISION.md)

Research stopped after testing the two highest-ranked mechanisms. The
third-ranked king-context opportunity carries higher cost and greater
tactical attribution risk, with adverse or inconclusive earlier campaigns
and no new isolated support. Retuning either failed term on the consumed
families would offer little new evidence. Pandamizu's separately successful
pawn and all-piece mobility experiments motivate future tests under a
new protocol and cannot establish a Pandafish strength gain. This stop uses
exhaustion of the planned, justified candidates after two misses, before
the three-miss ceiling.
[Ranked opportunities and transfer evidence](../tools/research/validation/v2-stage-4/ENTRY.md)

## Verification and remaining resources

Both Go modules passed normal, race and vet checks on the accepted tree
and H2 candidate. Pure-Go native and Linux ARM64 builds passed.
The pinned Stockfish 19 oracle validated the rule vectors and controlled
recovery replay. Seven fixed-depth UCI probes and the ordinary and legacy
ponder wire behavior matched between the entry and original v1.0. H2
matched its clean rebuild on the same UCI suite. Offline client fixtures
passed in the root suite. The repository evidence audit passed 72
inventories and 5,420 entries. The optional historical v0.19 release
attachment was outside this audit.
[Accepted checks](../tools/research/validation/v2-stage-4/final-validation) ·
[Entry UCI parity](../tools/research/validation/v2-stage-4/entry-validation/native-parity.json) ·
[H2 checks](../tools/research/validation/v2-stage-4/h2-validation) ·
[Evidence audit](../tools/research/validation/v2-stage-4/audit-final.json)

The receipts record 1,992.34 CPU-seconds and 1,204.74 occupied host-seconds.
With conservative allowances and rounding up, the debit is **0.571 CPU-hours, 0.339 host-hours
and 400 charged starts**, leaving 11.429 CPU-hours, 5.661 host-hours and
800 starts under the Stage 4 ceilings. The start debit comprises 128
competitive launches, 128 independent replays and 144 fixture allowances
for six root test-suite runs. The host debit counts concurrent slots once.
The 60 CPU-second and 15 host-second allowances cover untimed setup,
host sampling and final evidence work. The new validation evidence is
approximately 9 MiB. Before final publication the object store contained
108 KiB loose and 112.77 MiB packed.
[Compute ledger](../tools/research/validation/v2-stage-4/ledger.json) ·
[Go accounting](../tools/research/validation/v2-stage-4/ledger.go)

Stage 4 consumed screening rows 1–64. Rows 65–96, all 128 Stage 4
confirmation families and all Stage 5 allocations remain fresh. The
final ciphertext remains at SHA-256
`586da557c45c548d95638102dc5519efbe8f1a63625199872bcf2f8c2eb6c9f1`.
The entire Stage 6 schedule and compute reserve are intact.
[Opening allocation](STAGE_2.md#opening-allocations-and-final-commitment)

## Strength status and Stage 5 starting actions

Stage 2 established correctness and worker ownership improvements. Stage 3
had no promotion and Stage 4 supplied no qualified evaluation gain. The
accepted binary has no direct competitive improvement evidence against
original v1.0. The Stage 4 trials compared with the Stage 2 entry engine,
whose selected functional UCI signatures match v1.0. Neither those
signatures, the isolated development improvements nor Pandamizu's results
establish a strength transfer.

A separately authorized competitive research extension would be justified
before committing the Stage 6 reserve if the integrated development
comparison lacks a credible lead. The highest-priority follow-up is a
narrow contextual activity hypothesis with a demonstrably different
activation regime, such as rook access to useful files. Require new
diagnostics, an allocation-free cost check, and fresh families. A low-cost
search opportunity with a distinct measured rationale is the next route.
Keep the existing failed activity, pawn and selective-search experiments
in the decision history. The extension needs its own authorization and
budget.

After Stage 4 review, merge and separate Stage 5 authorization, start with
the frozen accepted engine. Qualify genuine default-disabled ponder hit,
stop, miss and legal reply behavior separately from strength. Carry the
Stage 2 low-clock flags into its 3+2 and short-clock checks. Preserve a
development-only direct comparison against v1.0 before any final schedule
can be opened.
