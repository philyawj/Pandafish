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
[Frozen source](s2-source.patch) · [Focused checks](s2-functional.txt)
· [Match plan](s2-screen-plan.json)

## Further leads

Stage 4B's lost rook endings are retained as diagnosis positions. A
production conversion adjustment needs evidence that links a specific
search or evaluation decision to the observed loss. H6 retains its
original 4.57% timing result and failed 5% exact-work gate. Either lead
can use the last development block only after a materially distinct
mechanism has been preregistered and sufficient capacity remains.
[Historical losses and H6](../../../../docs/STAGE_4B.md#remaining-research-and-stage-5-entry)
