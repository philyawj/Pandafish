# H2 decision · screened out

H2 scored **50.78%** with 28 wins, 9 draws and 27 losses. Across 32
complete pairs, the bins were 6/3/12/6/5, paired SD 0.3268 and exact
paired percentile 95% interval 39.84%–61.72%. All 64 games passed
independent replay. There were no excluded starts, faults, forced exits
or missing RSS samples. The 53% screening rule failed. No confirmation
opening was used. The branch retains the entry playing source.
[Whole-sample decision](h2-screen/stage4-result.json) ·
[Preregistration](H2_PLAN.md) · [Development observations](H2_DIAGNOSTICS.md)

The dispatch occupied the host for 475.74 seconds and used 752.38
aggregate CPU-seconds before replay. Worst-slot move p99 was 198.964 ms.
Maximum game wall time was 22.822 s, minimum pre-increment margin
496.43 ms and peak sampled RSS 17.78 MiB. Stage 4 rows 33–64 are
consumed. The remaining Stage 4 opening allocation is 32 unused
screening families and 128 untouched confirmation families. The
paired interval is wide and includes even play. The favorable
development surrogate and the 5.48% warm throughput cost did not
yield a qualifying equal-clock score.

The candidate is preserved at `509387ebee99a1672671d60f7835afc41b2089a3`,
native SHA-256
`a7aadc7c28a42415f11ca6776b9d81ffcfe96d2a741dc713db9d849938753701`.
The public manifests omit the machine hostname. The preserved local
run tree contains the untouched manifests and byte-exact trace
journals, and the public canonical attempts contain the clocks,
moves, PGNs and replay dispositions.
