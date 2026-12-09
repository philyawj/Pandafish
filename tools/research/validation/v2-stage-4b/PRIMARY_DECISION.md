# Stage 4B primary decision

**The independent promotion gate passed.** H5 scored **80.47%**
at 10+0.1 against the frozen Stage 4 entry engine over 128 untouched
reversed-color families. There were 190 wins, 32 draws and 34 losses.
Pair bins were 6/4/19/26/73 and the paired 95% interval was
75.59%–85.16%. The preregistered score and lower-bound criteria both
passed. All 256 counted games independently replayed, with zero
engine faults or forced exits. The minimum pre-increment margin
was 859.57 ms and peak sampled RSS was 19,824 KiB, with full game
coverage.
[Fixed schedule](primary-plan.json) · [Canonical matches and replay](primary)

The original dispatch and quiet-host continuation used the same
two native manifests and actor snapshots. The lane charged 259
actual starts and 256 replays. Three superseded launches belong
to the verified host interruption. A later brief Spotlight spike
cleared on its recheck, during which one pair completed. That pair
remains in the fixed sample. No observed game was replaced for a
performance or score outcome.
[Recovery](PRIMARY_RECOVERY.md) · [Spotlight observation](primary-resume-1-host-review-retry.txt) ·
[Recheck](primary-resume-1-host-review-retry-recheck.txt)

Playing time totaled 6,614.07 CPU-seconds and about 3,700 occupied
host-seconds, outside the paused interval and independent replay.
The independently qualified source is
`4257dbbc06f85cd9400d5f6f151f85f1c12f5633`, tree
`99367ce91db1f687c32e53a6891187a00ceddc7c`, with native SHA-256
`81b8495fd5a31a3bd70606bbe8a8171e2002a61318cbb3313e8c40ecda99019b`.
The separate direct v1.0 comparison uses this exact executable.
[Initial timer](primary-match.txt) · [First resume](primary-resume-1-slot-1.txt) ·
[Second resume](primary-resume-1-slot-2.txt) · [Frozen direct plan](direct-v1-plan.json)
