# Stage 6 runtime continuation protocol

The owner authorized diagnosis and runtime qualification on the byte-for-byte
frozen RC. The held-out campaign, the 384 replays and the playing sources stay
frozen. The final allocation is consumed. The prior two failed one-processor
soaks remain evidence for that profile.

## Diagnostic design and deployment profile selection

Go's `GOMAXPROCS` governs simultaneous execution of Go code. Pandafish starts
one search worker for a session. Its command reader, controller and runtime
goroutines can compete with this worker for Go scheduling time when restricted
to one logical processor. Sustained ordinary search relies on Go scheduling
for the input and controller. The existing speculative path also has a periodic
cooperative yield. The prior wire trace found the largest delay before the
controller handled `stop`. Compare the scheduler setting while holding the
engine bytes, workload and timing endpoints fixed.
[Go runtime documentation](https://pkg.go.dev/runtime#GOMAXPROCS) ·
[Go 1.25 default behavior](https://go.dev/doc/go1.25#runtime)

Run six bounded unloaded cells on the qualified M2 with the amended host
monitor and `caffeinate`. Cross `GOMAXPROCS=1`, `GOMAXPROCS=2` and an unset
`GOMAXPROCS` with the exact RC's native wire recording off and on. Use eight
ordinary infinite-search sessions per cell, five timed readiness probes, one
timed stop and a duplicate-output barrier per session. Send five probes at
400 ms intervals from the given search start. Record all end-to-end latencies,
and, with recording enabled, timestamps at stop handling, output and pipe
receipt. Use a separate startup handshake with scheduler diagnostics to record
the effective processor counts. The detector never reads any holdout game.

The selection rule is prospective. Prefer the unset deployment default when
both of its diagnostic cells meet the fixed 50 ms unloaded p99 ping and stop
targets with correct protocol and teardown. Otherwise use an explicit two-Go-
processor setting only if it passes both cells. An unset environment follows
Go's detected machine/affinity constraints, which can vary by deployment.
On the M2 this setting permits command goroutines to run alongside an active
search. It does not introduce a second chess worker. The already-qualified
competitive configuration continues to use `GOMAXPROCS=1`.

After diagnosing and recording the selected setting, run the original
30-minute soak, with its unchanged 50/100 ms targets, phases, duration and
one defined competing engine in the second half. Use the existing trace and
scheduler instrumentation. Recheck native ponder latency, practical clocks
with both colors and ponder states and the pinned credential-free actual
client under the chosen setting. Compare fixed-depth work against the exact
RC running at one processor. If the diagnostic or mandatory validation fails,
preserve the evidence and report the blocked configuration. Production playing
source changes require separate authorization.

## Selected native deployment profile

The bounded matrix ran on the frozen RC with sampled whole-host CPU idle
between 82.45% and 91.91% and no reported thermal pressure. Each cell had
40 readiness probes and eight stops. The table reports nearest-rank p99
latency in milliseconds.

| Go setting | Effective processors | Wire recording | Ping | Stop |
|---|---:|---|---:|---:|
| 1 | 1 | Off | 50.190 | 39.410 |
| 1 | 1 | On | 64.350 | 64.384 |
| 2 | 2 | Off | 25.081 | 0.159 |
| 2 | 2 | On | 25.129 | 0.205 |
| Unset | 8 | Off | 0.114 | 0.182 |
| Unset | 8 | On | 0.713 | 0.175 |

The longest traced one-processor stop took 50.030 ms to reach the command
handler. Removing trace recording reduced the worst observed latency at one
processor, but that cell still exceeded the unloaded ping target. The
single-processor restriction is sufficient to expose a scheduling bottleneck
in ordinary search on this host. The wire data cannot distinguish individual
command-reader, controller and operating-system scheduling delays within the
pre-handler segment.

Run final native validation with `GOMAXPROCS` unset under the prospective
selection rule. Go 1.25.0 selected eight processors on this native Darwin
ARM64 M2. Both default cells passed with the unchanged RC, and the explicit
two-processor cells were diagnostic controls. The sustained protocol
retains its 50 ms unloaded and 100 ms contended p99 limits, production
resource limits, amended host guard, four original phases and original
one-engine contention profile. The primary game condition remains the
separately qualified one-processor profile. Results on other platforms or
inside different CPU-affinity and quota limits require their own smoke checks.

## Prospective resource transfer

The completed campaign charged 2.895 CPU-hours, 1.595 occupied host-hours
and 777 starts against its original 9 / 4.5 / 960 reservation. Transfer
4 CPU-hours, 2 occupied host-hours and 150 starts from unused campaign capacity
to mandatory runtime and release work. The runtime/closing reservation becomes
7 CPU-hours, 3.5 host-hours and 390 starts, including the previously charged
1.446 CPU-hours, 1.202 host-hours and 223 starts. Keep at least 1 CPU-hour,
0.35 host-hours and 64 starts available for closing checks and packaging until
the new runtime gate passes. Stage 6 stays capped at 12 CPU-hours, 6 host-hours
and 1,200 charged starts. Overall v2 ceilings stay fixed. No new match or
replay uses the final allocation.
