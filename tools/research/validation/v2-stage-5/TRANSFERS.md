# Prospective descriptive transfer comparisons

After required Stage 5 qualification and remaining-budget reconciliation,
compare the frozen Stage 5 candidate against the published native engines
below if the controlled M2 host remains available. Use the Stage 2
`optional-transfers` allocation only. Both comparisons use 16 color
pairs at 10+0.1, strict clocks, fresh processes, one search worker per
engine, standard chess and disabled pondering. Use the same two-slot
partitioning and independent replay as the primary lanes. These samples
are descriptive and have no promotion rule.

| Reference | Families | Seed | Source | Darwin ARM64 executable SHA-256 |
| --- | --- | ---: | --- | --- |
| Pandatran v1.0 | Rows 1–16 | 20261209061 | `54c1551b95ebe9780078a90d17fbc896c64731f9` | `2f19a18b71bd2a01e52559974d91dd32900067b17dfbb5e2a5cdb10930b84279` |
| Pandamizu v1.0 | Rows 17–32 | 20261209071 | `1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe` | `a5212f0859eef84c3438346e23e4fb9a05fcaf373cc9a4a63de8d654d144f3a7` |

The native runner's increment CLI uses the engines' default option
settings in this lane. Pandafish has about 2 MiB of TT and 1 MiB of board
hints. Pandatran has a fixed 2 MiB TT. Pandamizu's managed Hash option
defaults to 32 MiB, with one thread, one PV, Neutral and 75 ms move
overhead. Disclose these resource and clock-policy differences with
measured RSS. Report W/D/L, score, pair bins and paired interval for
each direct comparison. Report finite logistic relative Elo estimates
descriptively. The two samples stay separate from all primary comparisons.

The [transfer harness patch](transfer-harness-source.patch) adds the
16-pair sample size to the existing Stage 4B dispatcher. Sharding,
archive, reporting and runner logic are unchanged. The built Go test
helper SHA-256 is
`6aab9378d419d1ac1add31e0a54a7a8496f459ad849705f2eae7c04b4cb292ae`.
[Pandatran manifest](pandatran-plan.json)
· [Pandamizu manifest](pandamizu-plan.json)
