# H4 development decision

History, reductions and guarded null cutoffs scored 31 wins, 13 draws
and 20 losses against entry at 10+0.1, or **58.59%** over 32 opening
pairs. Pair bins were 3/4/10/9/6 and the paired 95% interval was
48.44%–68.75%. All 64 games replayed with zero faults, exclusions or
forced exits. Minimum clock margin was 1,014.99 ms and peak RSS
17,776 KiB, with complete coverage. The trial consumed Stage 4 rows
65–96.
[Frozen plan](h4-screen-plan.json) · [Canonical match records](h4-screen)

The null-probe stack advances to the provisional candidate pool.
Its 58.59% point estimate is close to the H1-only screen's 57.81%
on a different time control and different families. The sample
offers no direct estimate of the null probe's marginal effect.
The deeper fixed-work improvement supports another experiment
on a genuinely deeper parent. The H5 stack uses H1 and H2, each
with a separate advancing result on the entry engine. That choice
leaves H4's speculative cutoffs out of the first combined test
and avoids attributing H1's established development signal to null.
[H1 decision](H1_DECISION.md) · [Production UCI depth probes](h4-session-depth.jsonl)

H4 used 1,694.30 CPU-seconds and 957.72 occupied host-seconds for
play. The sample charges 64 actual starts and 64 independent
replays. Frozen source `85b0bba51c204fd073a2fd0027eef1c6a38d777e`
builds native SHA-256
`b9d1585c10473773cedd3e68d2c34e80640f973811e5e8cee3025b15d032c682`.
[Build](h4-build.txt) · [Focused checks](h4-focused.txt) · [Match receipt](h4-match.txt)
