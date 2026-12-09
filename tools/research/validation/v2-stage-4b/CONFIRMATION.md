# Stage 4B independent qualification

Freeze the screened H5 binary, SHA-256
`81b8495fd5a31a3bd70606bbe8a8171e2002a61318cbb3313e8c40ecda99019b`,
playing source `4257dbbc06f85cd9400d5f6f151f85f1c12f5633`. It contains
only the H1 history/reduction policy and original H2 contextual
evaluation. Development diagnostics, the 80.47% integrated screen
and the clean native build support this selection. No playing source
or parameter changes after selection join either independent sample.
[Selection](H5_DECISION.md) · [Validation](stack-validation)

1. Primary confirmation uses Stage 4's 128 untouched confirmation
   families at 10+0.1 against the frozen Stage 4 entry engine. The
   two-slot seed base is 20261208410. Confirm at score at least 55%
   and paired two-sided 95% lower bound above 50%, with complete
   independent replay and the stage reliability checks.
2. After primary success, use original v1.0 as the direct reference
   at 10+0.1, with the same candidate and reliability/statistical gate.
   Use the disjoint 96 remaining Stage 3 confirmation families, rows
   33–128, with seed base 20261208411. Fixed-sequence testing
   handles the two claims at the stage's nominal level.

Both samples retain their fixed sizes, strict clocks, fresh processes,
and the qualified native runner. Unfinished or invalid samples never
support a strength claim. Verified infrastructure interruptions use
the original journals and charge every launch. At observed H4
throughput, these samples take about 1.86 occupied host-hours before
headroom. The plans reserve at most 4h55m jointly, with independent
replay and closing work inside the remaining Stage 4B capacity.
The Stage 6 holdout stays sealed.
[Primary plan](primary-plan.json) · [Direct plan](direct-v1-plan.json) · [Stage rules](PLAN.md)

Both fixed comparisons completed and passed with the same executable.
The primary scored 80.47% over 256 games. The direct v1.0 comparison
scored 78.39% over 192 games. Each sample independently replayed.
[Primary decision](PRIMARY_DECISION.md) · [Direct decision](DIRECT_DECISION.md)
