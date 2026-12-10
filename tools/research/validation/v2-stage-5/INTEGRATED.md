# Integrated prequalification decision

The frozen H5 playing policy with genuine default-disabled pondering
scored **80.47%** versus original v1.0 in 64 games at 10+0.1. The
score was 50 wins, 3 draws and 11 losses over 32 independent reversed
opening families. Pair bins were 1/0/9/3/19 and the paired 95%
interval was 71.09%–89.06%. The 55% observed and positive paired
lower-bound gate passed. The observed score also exceeded the Stage 4B
material-regression review threshold.
[Frozen plan](integrated-plan.json) · [Match evidence](integrated)

Both slots completed and independently replayed their entire samples.
There were zero engine faults, exclusions or forced exits. The minimum
pre-increment clock margin was 1.071 s, the largest response was
403.62 ms, and peak RSS was 17,136 KiB with complete coverage.
All 32 reserved Stage 5 integrated families were consumed.
[Candidate identity](CANDIDATE.md)

The two-slot launch used 881.58 occupied host-seconds and
1,597.79 aggregate CPU-seconds before replay. The separate Stage 6
projection scales the exact integrated build's measured play and
replay, stresses play by 10%, and prices all 96 recovery games at
the slower slot's stressed p95 as if they were serial. The stressed
primary is 1.64 host-hours and 2.95 CPU-hours. Including recovery,
the estimate is 2.75 host-hours and 5.17 CPU-hours within the
campaign's 4.5/9-hour reservation. The protected runtime reservation
stays at 1.5 host-hours, 3 CPU-hours and 240 charged starts.
[Projection](stage6-forecast.json) · [Projection source](forecast.go)

The Stage 6 primary still requires all 192 sealed families and the
same statistical gate. The integrated result supplies development
prequalification and measured campaign feasibility.
[Stage 6 commands and recovery](RUNBOOK.md#stage-6-handoff-procedure)
