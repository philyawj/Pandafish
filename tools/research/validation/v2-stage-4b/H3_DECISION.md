# H3 development decision

The combined root-scout and bounded deeper-TT package scored 25 wins,
15 draws and 24 losses at 5+0.05 against entry, or **50.78%** over 32
opening pairs. Pair bins were 4/3/15/8/2 and the paired 95% interval
was 41.41%–59.38%. All 64 games independently replayed with zero faults,
exclusions or forced exits. The minimum clock margin was 525.90 ms
and peak sampled RSS was 17,584 KiB with complete evidence.
[Frozen plan](h3-screen-plan.json) · [Canonical match records](h3-screen)

The trial is inconclusive and stays outside H5. Root-only cold scouts
saved 22.56% of nodes at depth six with equal scores and choices.
In the complete warm session, where deeper bounds and iterative
ordering apply, the combined node savings fell to 4.59%. These
measurements support an opportunity for further search work. They
offer weaker integration evidence than the directly advancing H1
and H2 policies. The two components could receive an exact root-only
ablation later under a separately scheduled experiment.
[Cold and warm analysis](RESEARCH.md#follow-up-work-and-host-hold)

The match took 726.35 CPU-seconds and 479.09 host-seconds.
The 64 launches, 64 independent replays and Stage 3 rows 65–96
remain charged to this trial. Frozen source
`97a5e7c7da2590bc2d20a313659299ea3c8ce90a` builds native SHA-256
`01f1558ce35d59c774af3e7ca027e784f9e33ca58f59d3c51e7917e53ddd3d3d`.
[Build](h3-build.txt) · [Focused checks](h3-focused.txt) · [Match receipt](h3-match.txt)
