# H1 decision · screened out

H1 scored **52.34%** with 26 wins, 15 draws and 23 losses. Across 32
complete pairs, the bins were 3/5/14/6/4, paired SD 0.2794, and the exact
paired percentile 95% interval was 42.97%–61.72%. All 64 games independently
replayed. There were no excluded starts, faults, forced exits or missing
RSS samples. The 53% screening rule failed. No confirmation opening was
used and no reweighting follows. Restore the Stage 4 entry playing source.
[Whole-sample decision](h1-screen/stage4-result.json) ·
[Preregistration](H1_PLAN.md) · [Development observations](H1_DIAGNOSTICS.md)

The dispatch occupied the M2 for 465.94 seconds and used 706.32 aggregate
CPU-seconds, before replay. Worst-slot move p99 was 198.975 ms, maximum
game wall time 22.117 s, minimum pre-increment margin 511.71 ms and peak
sampled RSS 17.73 MiB. Stage 4 screen rows 1–32 are consumed. The stage
retains 64 fresh screen and all 128 confirmation families. The result
is a completed screening miss, with a broad interval around even play.

Frozen H1 source is commit `d223ba4ddd64d2340c1b9f48a21f3f815d6d7ca9`
and binary SHA-256 is
`c1cf9473a86d968de8d28763d014d3a3bf2a8cc12cacd09e0f9fc9f61ab18400`.
The public manifests follow Stage 2 practice and omit the local hostname.
The original manifests and byte-exact trace journals remain in the local
run tree. The committed attempt records contain the canonical turns,
PGN, clock arithmetic and full replay dispositions.
