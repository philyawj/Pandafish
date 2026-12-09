# Direct comparison against original Pandafish v1.0

**The direct strength gate passed.** The independently qualified H5 engine
scored **78.39%** at 10+0.1 against the original published v1.0 binary.
It won 134 games, drew 33 and lost 25 over 96 fresh color-swapped opening
pairs. The five pair bins were 2/6/18/21/49. The exact paired 95% interval
was 72.92%–83.59%. The fixed-sequence comparison passed after the primary
qualification on a disjoint set of families. All 192 games independently
replayed with zero engine faults or forced exits. Minimum pre-increment
margin was 818.43 ms and peak sampled RSS was 20,976 KiB, with coverage
on every game.
[Fixed schedule](direct-v1-plan.json) · [Canonical result](direct-v1/stage4-result.json) ·
[Slot 1 replay](direct-v1-slot-1-replay-time.txt) · [Slot 2 replay](direct-v1-slot-2-replay-time.txt)

Both actor manifests record the same H5 native SHA-256
`81b8495fd5a31a3bd70606bbe8a8171e2002a61318cbb3313e8c40ecda99019b`
used in the primary sample. The v1.0 reference SHA-256 is
`085346c77e8d4e0040a9002e4182714a9ff3cab950b6ed4e88b654ffa01624e3`.
The sample consumed rows 33–128 of the Stage 3 confirmation allocation.
This result demonstrates a substantial head-to-head gain at equal time on
the qualified M2. It is Stage 4B evidence. The Stage 6 holdout stays sealed.
[Slot 1 manifest](direct-v1/slot-1/manifest-public.json) · [Slot 2 manifest](direct-v1/slot-2/manifest-public.json) ·
[Primary decision](PRIMARY_DECISION.md)

A host interruption near the end left 95 completed pairs. Only the original
unfinished slot resumed. There were 194 actual starts and 192 counted
replays. The two superseded launches were charged. Dispatch and resumed
play totaled 5,133.15 CPU-seconds and 2,953.64 occupied host-seconds,
excluding the pause and replay.
[Recovery](DIRECT_RECOVERY.md) · [Initial timer](direct-v1-match.txt) ·
[Resumed timer](direct-v1-resume-1-slot-1.txt) · [Stage ledger](ledger.json)
