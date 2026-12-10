# Prospective Stage 6 host-policy amendment

Owner authorization after the second resume permits a prospective change
to host readiness and interruption criteria. The individual-process
70% trigger remains the rule for the three historical interruption
receipts. It produced stops on a system with eight cores and stopped
runs with positive clock margins, complete RSS samples and no recorded
engine faults in the retained pairs. Volume-wide disabling of Spotlight
indexing and searching was confirmed by a read-only check. Core Spotlight
and media analysis nevertheless recurred. The amendment governs only
future monitoring and recovery. It leaves the original sealed schedule,
runner build, both manifests, clocks, completed pairs, scoring, faults and
decision rule in place.

## Objective criteria

Use the same qualified M2, AC power, Low Power Mode off, `caffeinate`,
two match slots, one worker per actor and the existing runner watchdogs.
Sample `top` aggregate idle in its second, one-second interval, `pmset`
power and thermal limits, and process load. Aggregate idle is host-wide
and does not distinguish performance from efficiency cores. Individual
CPU percentages are diagnostic. Record actual scheduling and lane
telemetry because idle capacity alone cannot establish fair timing.
[Apple CPU activity definitions](https://support.apple.com/guide/activity-monitor/view-cpu-activity-actmntr43452/mac)
· [Apple thermal state model](https://developer.apple.com/documentation/foundation/processinfo/thermalstate-swift.enum)

- Start after three samples separated by five seconds with at least 20%
  aggregate idle, AC, Low Power Mode off, no explicit thermal restriction
  below the play limits and no active unplanned Stockfish process. Check
  stable run identities and remaining runner and shared budgets first.
- During play and soak, sample every 15 seconds. Interrupt for AC loss,
  Low Power Mode activation, three consecutive unavailable samples, or
  three consecutive reported thermal restrictions below 80% CPU speed
  or scheduler capacity or below four available CPUs. When `pmset`
  reports no recorded limit, record that status as the thermal proxy.
- Interrupt for three consecutive samples with less than 15% aggregate
  idle and impairment on at least two samples. Impairment is a monitoring
  timer wake more than 100 ms late, live-game trace silence over three
  seconds, a recent recorded clock response leaving at most 250 ms
  before increment, or a recently completed attempt using less than
  0.70 aggregate runner-and-engine CPU-seconds per occupied slot-second.
  In the soak, the previous measured UCI ping exceeds 100 ms in place
  of game-only signals. Five consecutive samples below 5% aggregate
  idle also interrupt. These sustained criteria cover roughly 30 and
  60 seconds respectively. Three consecutive samples showing unplanned
  Stockfish above 10% of one core also interrupt play or soak.
- Do not inspect outcome, color, move choice or actor identity in a host
  signal. Game measurements use attempt timing and clock arithmetic
  only. The runner's own faults, strict clocks, independent replay and
  reliability gate remain authoritative. Preserve valid pairs and
  counted faults after an independently evidenced infrastructure stop.

## Development-only validation and pooling boundary

Prospectively use the first four Stage 2 10+0.1 calibration families.
Assign two reversed-color pairs to each frozen runner. Play the exact
RC against itself once on the ordinary host and once with two additional
single-worker RC searches. Each lane has eight game starts and eight
independent Stockfish replays, with a maximum of 32 charged starts.
The synthetic workload exercises at least the CPU order of magnitude
seen in the earlier interruptions. It establishes capacity and clock
safety for these fixtures and cannot replicate all system I/O or
heterogeneous core scheduling.

The initial ordinary fixture stopped at the runner's conservative
two-color CPU reservation. The 12-minute slot cap fell short of the
666-second remaining-pair reserve plus 54.66 measured CPU-seconds in
slot 1. Both original fixture journals are preserved, with five starts
charged, including the other slot's graceful interruption. The retried
development-only fixture raises the per-slot cap to 20 minutes while
retaining the eight-minute wall cap and four started games per slot.
Inputs, clocks and measurement thresholds stay fixed. This incident
occurred in the development-only fixture.

Require both fixture lanes to complete every pair and replay, with zero
faults, positive margin above 250 ms, complete RSS and peak RSS at most
64 MiB. Require worst-slot p99 move response no more than 1.25 times the
ordinary lane, and loaded CPU per occupied slot-second at least 0.70
and at least 80% of ordinary on each slot. Require observed background
activity above the former per-process trigger or the deliberately
defined load verified by process CPU. Validate isolated load, sustained
interference, instrumentation outage and thermal cases with deterministic
Go tests. Do not open the final allocation for this validation.

Pooling requires exact actor and manifest continuity, passed fixtures,
the original reliability gate, and a closing review of scheduling and
clock telemetry by operational epoch. Record an activation timestamp
before the first amended dispatch. The 30 pre-amendment counted games
and 354 subsequent counted games retain their original dates and
conditions. Compare the pooled individual move-response p99 and
pre-increment margin p01, and aggregate CPU per occupied slot-second
across the two epochs without using W/D/L.

The amended-epoch response p99 must be at most 1.25 times pre-amendment,
margin p01 must exceed 250 ms, and CPU per occupied slot-second must be
at least 0.70 and at least 80% of pre-amendment. Keep the original
positive-margin and reliability rules on all counted games, including
extremes. A capacity or clock discontinuity by these checks, an
unexplained reliability defect, or incomplete replay blocks the combined
claim. The four development families provide a bounded operational check
with limited statistical coverage. The final interval uses the complete
prescribed pair sample exactly once.

## Development fixture decision

All eight games per lane completed and independently replayed with zero
faults, forced exits or missing RSS observations. The two defined-load
competitors used 286.20 CPU-seconds over 144.49 seconds, equivalent to
1.98 fully utilized cores during their shared window.

| Measurement | Ordinary host | Two defined search workers |
| --- | ---: | ---: |
| Worst slot response p99 | 403.20 ms | 395.89 ms |
| Minimum pre-increment clock margin | 1,159.14 ms | 884.87 ms |
| CPU per occupied slot-second, slots 1 / 2 | 0.901 / 0.902 | 0.911 / 0.907 |
| Peak sampled RSS | 16,624 KiB | 17,712 KiB |

The deterministic policy checks and the matched fixture gate passed.
Activation was recorded at 05:26:34 UTC on December 10, 2026. The
held-out campaign uses the original two journals for the remainder.
The initial fixture's five charged starts and the 16 subsequent fixture
games and 16 independent replays are included in Stage 6 accounting.
