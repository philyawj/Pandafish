# H2 development decision

The contextual tapered evaluator advances to provisional integration.
It scored 37 wins, 12 draws and 15 losses at 5+0.05 against the frozen
entry engine, or **67.19%** over 32 reversed-color opening pairs.
Pair bins are 3/3/7/7/12 and the paired 95% interval is 55.47%–78.13%.
All 64 games replayed independently with no fault, excluded attempt
or forced exit. The smallest clock margin was 513.99 ms and peak
sampled RSS was 18,256 KiB. Sampling covered every game. The screen
uses Stage 3 rows 33–64 and has no place in a confirmation interval.
[Frozen plan](h2-screen-plan.json) · [Canonical match records](h2-screen)

The two-slot match used 715.21 CPU-seconds and 465.96 host-seconds.
Replays used 1.73 CPU-seconds and 1.61 host-seconds. The game and
replay charge is 128 starts. The earlier media workload prevented a
qualified cost claim from the first two warm runs. Three clean
preflight observations allowed dispatch, and the sampled playing
windows showed stable power, CPU and thermal conditions.
[Match receipt](h2-match.txt) · [Host observations](h2-screen-preflight-3.txt) ·
[Cost diagnostics](RESEARCH.md#follow-up-work-and-host-hold)

The tested playing source is
`af0c2b9d607bceafda0564521de65b3c794ea193`, native executable SHA-256
`a8edbf8e81d778b5139b1414e0514a0e848e583a109aaa76d29f8c8a68d2a483`.
The focused checks initially found three quiescence expectations
anchored to the old score scale. Both forced-evasion lines still
reproduced. Test commit `e622749` updated the material-band examples,
retained the exact exhaustive check for the quiet evasion and changed
no playing code. Search cancellation, mirror, terminal, rules oracle
and UCI controls passed before the screen.
[Original fixture failures](h2-focused-initial.txt) · [Passing checks](h2-focused.txt)

The loss-corpus choice probe yields a mean thresholded reference loss
of 6.375 cp for H2 and 4.625 cp for entry on eight earlier development
roots. It retains an adverse choice without an illegal move, new mate
or overrun. The selected games and close sample timing give this a
diagnostic role. Equal-clock play independently replayed the larger
67.19% screen above.
[Reference disagreement records](h2-loss-reference)
