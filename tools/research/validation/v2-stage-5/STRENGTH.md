# Stage 5 strength register

The independently qualified H5 entry plays all marginal comparisons unless
a new baseline passes the Stage 5 promotion rule. Pondering is disabled.
The integrated prequalification cohort is reserved separately.
[Prospective samples](PLAN.md#prospective-samples)

## S1 · guarded null probe on H5

H4 improved the H1 stack's fixed-work depth-seven node count and scored
58.59% against Stage 4 entry. Its parent and clocks differed from the H1
screen. The marginal comparison on H5 is still open. H5's contextual
score and quieter search shape could make a static trigger more
discriminating, or leave less work to save.

Try one depth-adaptive null probe at a narrow non-mate window with a
favorable static score. The shallow lane requires materially sufficient
moving-side pieces and a pawn. Block repeated nodes, check and live en
passant. Isolate the synthetic position from real repetition, TT,
killers and history. Deeper would-be cutoffs need a reduced legal
verification with speculative pruning suspended. A pass cannot store
a bound for the real position. Test zugzwang, narrow mate windows,
repetition state, cancellation state restoration and en passant.

Measure probe and cutoff activation, including verification and net
node cost on warm historical roots and deep controls. Enable a 32-pair
10+0.1 screen against H5 on Stage 5 screen rows 1–32 if correctness
passes and meaningful activation is observed. The score rule is in
the prospective protocol. Record a seed, hashes and launch manifest
before the first start. Borderline evidence requires a mechanism-specific
diagnostic before any refinement or independent confirmation.
[Historical H4 decision](../v2-stage-4b/H4_DECISION.md)

The frozen S1 source is `3e33791da3248d8858f71a7d3554e1761ed566b6`,
Darwin ARM64 SHA-256
`91b7d485066350af6bcc4c3a05ef8a59c663663248570e62c9d8fdca92563bae`.
At depth seven it activated in five of six positions, preserved the
selected moves and scores, and saved 10%–13% of nodes in three middle
games. The rook endgame did not activate. The deep guard witness
separately exercised verification and cancellation, which matters
because the depth-seven positions did not reach that verification path.
These observations support the allocated 10+0.1 comparison.
[Frozen source](s1-source.patch) · [Development fixture](s1-functional.txt)
· [Deep verification](s1-deep.txt) · [Match plan](s1-screen-plan.json)

S1 scored **46.09%** against H5, with 21 wins, 17 draws and 26 losses
and a paired 95% interval of 39.06%–53.13%. The pair bins were
3/4/21/3/1. All 64 games independently replayed with zero faults,
exclusions or forced exits. The minimum clock margin was 863 ms and
peak sampled RSS was 20,368 KiB. A brief Quick Look CPU spike cleared
on recheck. The complete sample retained both colors of all families.
Compute charged 64 launches and 64 replays. The source misses the
screen gate and is retired.
[Canonical match records](s1-screen) · [Match receipt](s1-match.txt)

## S2 · root scouts with equal-depth table reuse

The Stage 4B H3 package combined root scouts with deeper TT cutoffs. Its
32-pair score of 50.78% does not isolate the root change. Test a root-only
policy on H5, preserving the existing equal-depth TT rules. Search the
first move at normal width, scout later eligible moves against the
incumbent, and repeat in the normal window before promoting any strict
improvement. Preserve stable ties and full-window handling at shallow
depths and mate bounds. Check restricted roots, cancellation, repetitions
and mate outcomes. Measure changes to work and decisions on cold and
warm positions. Allow the 32-pair 5+0.05 block on rows 33–64 if correctness
passes and root pruning saves work in relevant fixtures.
[Historical H3 decision](../v2-stage-4b/H3_DECISION.md)

The frozen S2 source is `b54d4f0c194478cde7c23f5bd0d9cd353e94afff`,
Darwin ARM64 SHA-256
`553902f050fd2c6d455f873e298ad78eeda2186f111ffa83416479e9cf423f24`.
Focused search, TT, timing, terminal and protocol fixtures passed.
The fixed-depth warm control visited 27,242,362 nodes over 1,145
positions versus H5's 41,497,592, a 34.35% reduction at nominal depth
five. Choices and scores can change with the earlier selective
decisions exposed by the scout. Time from this unpaired diagnostic
is descriptive. The effect is large enough to justify the allocated
equal-clock screen.
[Frozen source](s2-source.patch) · [Focused checks](s2-functional.txt)
· [Warm work report](s2-work-report.json) · [Match plan](s2-screen-plan.json)

S2 scored **57.03%** against H5, with 30 wins, 13 draws and 21 losses
and a paired 95% interval of 46.09%–67.97%. The pair bins were
3/6/11/3/9. All 64 games independently replayed with zero faults,
exclusions or forced exits. The minimum clock margin was 561 ms and
peak sampled RSS was 18,336 KiB. The screen advances S2, the only
advancing marginal candidate, to the single 128-pair 10+0.1 independent
comparison. The confirmation uses the same S2 executable and H5
reference. It consumes the freshly reserved Stage 5 confirmation
families and shares no families with the screens or integrated sample.
[Canonical screen records](s2-screen)
· [Confirmation plan](s2-confirmation-plan.json)

The fixed independent sample scored **50.98%** at 10+0.1 over 128
pairs, with 100 wins, 61 draws and 95 losses. Its paired 95% interval
was 45.51%–56.45%, with bins 17/24/49/13/25. Both promotion thresholds
failed. All 256 counted games independently replayed, with zero engine
faults or forced exits. Peak RSS was 19,312 KiB and the smallest clock
margin was 824 ms. The original manifests preserve the six superseded
starts from two workload interruptions. The sample consumed all
128 Stage 5 confirmation families. No repeat or promotion follows.
[Independent match records](s2-confirmation)
· [Host interruptions and recovery](S2_RECOVERY.md)

An isolated provisional integration had exact moves, scores, depths
and nodes on the 1,145-root ordinary test against the S2 binary.
This verifies compatibility of the search change with pondering.
The independent strength decision keeps S2 outside the candidate.
[Provisional source patch](s2-provisional-source.patch)
· [Exact-work comparison](s2-provisional/parity.json)

## Further leads

Stage 4B's `...f6` loss has rooks and multiple minor pieces on both
sides. In the distinct pure rook-ending witness, the engines and
Stockfish shared `...Kc6` despite a large score discrepancy. These
cases leave search horizon and evaluation as possible causes, with
insufficient evidence for a targeted production conversion change.
H6 retains its original 4.57% timing result and failed 5% exact-work
gate. The two completed competitive packages and the independent
confirmation close the marginal lane. Stage 5 retains H5.
[Historical losses and H6](../../../../docs/STAGE_4B.md#remaining-research-and-stage-5-entry)
