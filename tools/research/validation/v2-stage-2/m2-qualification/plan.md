# M2 qualification pre-registration

Resume Stage 2 on PR #45 from cd9fedbece4964a09b066aac049746883de5bbbb.
Carry forward 0.30 CPU-hours, 0.01 occupied host-hours and 205 starts charged.
The frozen Stage 2 engine, runner, Stockfish oracle, calibration files and
sealed final commitment match the Stage 2 handoff.

Use the two existing eight-pair calibration schedules at 5+0.05 and 10+0.1.
Use single-slot dispatch on AC with a sleep assertion and no concurrent
chess, builds, or substantive workload. Observe host power, load and thermal
status at boundaries and during play. Start the longer profile only after
the first run is complete. Durably charge all starts and watchdog attempts.
Bound each match according to its frozen manifest and outer watchdog, and
the two independent audits to two minutes each. The initial reservations
are 32 starts, 2.25 CPU-hours and 50 host minutes including audit slack.
This fits within the inherited budget with room for practical-clock checks
and a justified two-slot follow-up if required.

Primary profiles require eight complete pairs each, independent audit,
four starts per first-color assignment, no game faults or forced exits,
positive pre-increment margins and RSS coverage below 64 MiB per process
at 500 ms cadence. Record game and response tails and inspect the worst
observed margin. Use the 10+0.1 pair mean game durations as independent
observations for the capacity forecast, show observed means and maxima
separately, and report variance and limits. Calculate a one-sided 95%
Student-t planning upper bound using the eight pair means, carry measured
playback and invocation overhead per game, add 60 seconds fixed overhead,
and check sensitivity to a 10% uplift to elapsed game time for a future
candidate. Report projected wall for 384 required starts and residual wall,
CPU and 480-start recovery reserves. The roadmap targets at most 3.75
occupied host-hours with a 4.5-hour primary ceiling. A second slot is
investigated only if the single-slot forecast lacks the required margin.
No final holdout bytes are opened beyond verifying the ciphertext digest.

If needed, split each original eight-pair pilot into two four-pair jobs
that run concurrently with the same frozen engine, runner and clocks.
Each slot gets two candidate-white-first and two candidate-black-first
pairs. Replay every result. Both profiles must improve host throughput by
at least 35%. Aggregate CPU per game may increase by at most 30%, and the
larger slot p99 may increase by at most 25% over the single-slot control.
Require the same process, margin and RSS checks in both slots. Forecast
the primary sample at 96 pairs per slot from the slower slot's one-sided
95% upper estimate, including measured overhead and the same 10% stress
sensitivity. Count occupied wall once across the overlapping jobs.

Run a separate real-clock practical safety fixture on 3+2 and very low
remaining times, both colors, in the exclusive window. Preserve all prior
functional fixtures and their conclusions.
The practical controls use one complete reversed-color pair each. Their
starts are the first and second lines, respectively, of the earlier 16-ply
development-only calibration file. Use 180,000 ms + 2,000 ms and 80 ms +
5 ms, with per-game watchdogs of 12 minutes and 15 seconds. Reserve 25
host minutes and 75 CPU minutes for 3+2, and 35 host seconds and 105 CPU
seconds for the low-clock run, plus two minutes of independent audit per
profile. These ceilings fit the inherited Stage 2 budget with the
single-slot pilots. These two families characterize practical clocks and
have no role in the primary capacity forecast.

## Host interruption decision

The 10+0.1 run completed and passed independent replay. During that run,
macOS started sustained media analysis and Spotlight indexing. The
original clocks, games and timings remain in the ledger. The observed
contention means the run cannot establish controlled 10+0.1 timing.
The later 3+2 and 80 ms + 5 ms cases are separately labeled practical
safety observations under that maintenance load. This change keeps the
work bounded and preserves contention findings. Controlled clock tails
and capacity still require a quiet host.

If the host settles, use the predeclared two-slot pilots on the same
opening families. The 10+0.1 diagnostic lacks the recovery margin even
before a two-slot comparison. Do not repeat its completed rules and
clock validation. For the 10+0.1 throughput comparison, require a 35%
improvement over a favorable serial reference equal to the original
engine process CPU sum divided over its 16 games. This deliberately
omits single-slot waits, serial runner work and replay from the reference.
Clock tails and per-game CPU are also compared with the recorded original
run as diagnostics. Any accepted capacity comes from the clean two-slot
absolute forecast, with the 5+0.05 comparison retaining its clean
single-slot control. Retest the 80 ms + 5 ms practical fixture once on
the quiet host to distinguish its observed contention flags from a
repeatable clean-host failure. Retain both outcomes.
