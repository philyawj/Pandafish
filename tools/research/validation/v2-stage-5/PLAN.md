# Stage 5 prospective protocol

Stage 5 starts on `development/v2-stage-5` from PR #48's merge commit
`3a782c8a330ea1ed9f32daae6642daff50a41abb`. GitHub reports the PR
merged and the remote main ref matches. The stage starts with the
independently qualified H5 playing source. [Stage 4B handoff](../../../../docs/STAGE_4B.md)

## Order and isolation

1. Freeze the entry engine, original v1.0, and qualified runner separately.
   Preserve source and executable identities and the encrypted schedule commitment.
2. On H5 implement hit-aware time and completed-line reply reporting. Retain
   ordinary search traversal, clocks, root ordering, evaluator and rules.
   Compare fixed-depth moves, scores, and nodes against the frozen H5 binary.
   Require exact completed depth, move, score and nodes across the 1,145
   historical warm roots. Investigate a controlled median search-time
   increase greater than 5% across three alternating pairs.
3. Qualify pondering separately. Exercise deterministic worker and clock
   transitions, including both colors, every remaining clock from 0 to 10 ms
   and increments of 0 and 5 ms. Cover pipe and subprocess lifecycle and 1,000
   seeded command sequences. Run normal and race checks. Measure p50, p95,
   p99 and maximum ping/stop latency in unloaded and one-competitor tests.
   Measure idle, active and parked process CPU and RSS. Check real-clock
   safety at 3+2 and the qualified 5+0.05 lane, with pondering on and off.
   Treat the historical 80+5 ms stress flags as evidence about the
   unqualified profile. Investigate every real flag in a required lane.
   Run the pinned actual offline lichess-bot workflow and independently
   check its moves and recorded clock commands.
4. Keep experimental playing changes on separate candidate sources. Screen
   guarded null pruning on H5 first at 10+0.1 after correctness and
   activation probes. Evaluate a root-only scout or targeted conversion
   correction next according to adverse evidence. A third screen is
   available for a materially distinct hypothesis. H6's historical failure
   and its 5% gate stand. Apply the three-miss stop rule.
5. Select one playing configuration. If one independent marginal test
   passes, integrate that change with pondering and recheck attribution.
   Otherwise integrate H5 with pondering. Freeze the complete candidate
   before prequalification. Run final source and provenance checks and
   record a reproducible handoff with explicit gate status.

## Prospective samples

Use the existing Stage 2 allocation and ancestry audit. Opening files
remain independent by their reserved assignments. Use `stage5-screens`
in disjoint blocks of 32 families in trial order, with both colors. Use
5+0.05 for a shallow mechanism and 10+0.1 for depth-sensitive work,
declared before launch. Screen against H5 or an independently qualified
immediate parent. Advance at 55% with sound legality, replay, clock and
resource evidence. A 50% through below 55% screen can justify one fresh
follow-up for a concrete, predeclared activation or diagnostic finding.
A score below 50% retires the tested version. Follow-ups use development
blocks, and only a version with a qualifying screen is eligible for
confirmation.

Freeze one optional marginal candidate and test once at 10+0.1 on all
128 `stage5-confirmation` families against its qualified parent.
Promotion requires observed score at least 55% and a paired two-sided
95% lower bound above 50%. There is one candidate-selection decision
and one independent marginal test. No repeat after a failed test.
An integrated stack would require its own independent marginal test
within this same reserved sample. Preserve all exploratory results.

The integrated prequalification uses all 32 `integrated-prequalification`
families at 10+0.1 versus original v1.0 with both colors. Advancement
requires at least 55% observed score and a paired two-sided 95% lower
bound above 50%. Investigate any material regression signal, including
a score below the Stage 4B direct result's 72.92% lower bound, while
acknowledging sampling differences. Advancement also requires complete
independent replay, no engine faults or forced exits, positive strict
clock margins and complete sampled peak RSS at or below 64 MiB. Apply
these reliability checks to optional strength screens and confirmation.
Pondering is disabled throughout all primary strength lanes. This
development comparison does not use or replace Stage 6 qualification.

Optional descriptive transfer matches use only `optional-transfers`
after mandatory gates and compute reconciliation. No new allocation is
needed for the planned work. Follow the existing two-slot Go runner,
match archives and recovery procedure. Check host conditions and allow
no overlapping controlled workloads. [Runner protocol](../../../benchmark/README.md#v2-qualification-protocol)
· [Recovery](../v2-stage-4b/RUNBOOK.md)

## Resource reservations

The cumulative entry debit through Stage 4B is 6.823 CPU-hours, 4.012
host-hours and 2,484 starts. The 16 CPU-hour, 8 host-hour and 1,600-start
stage ceiling does not inherit unused Stage 4B allocations. Stage 6
retains 12 CPU-hours, 6 host-hours and 1,200 starts.

| Work | CPU-hours | Host-hours | Charged starts |
| --- | ---: | ---: | ---: |
| Pondering, actual client, and practical clock qualification | 4 | 2 | 220 |
| Integrated prequalification with independent replay | 2 | 1 | 160 |
| Closing verification | 1 | 0.5 | 80 |
| Recovery headroom across the stage | 1.5 | 0.75 | 104 |
| All optional strength diagnostics and games | 7.5 | 3.75 | 1,036 |

Three screens and one full confirmation reserve 896 starts including
independent replay. The remaining 140 in that lane cover scoped
diagnostics or optional transfers after mandatory work. Within
feature validation, the 1,000 command cases reuse fixture sessions.
Record each applicable fixture game start, its replay and every
repeat, as well as a conservative session allowance for test-only work.
The planned integrated sample consumes 128 starts before recovery.
Recalculate actual capacity against durable receipts before each launch.

The sealed final schedule SHA-256 is
`586da557c45c548d95638102dc5519efbe8f1a63625199872bcf2f8c2eb6c9f1`.
Keep all 192 final families sealed and unplayed. The final sample's 384
launches and 384 independent replays consume 768 starts. The roadmap's
480-start campaign reservation needs reconciliation with replay and
runtime checks within the existing 1,200 total before Stage 5 closes.
