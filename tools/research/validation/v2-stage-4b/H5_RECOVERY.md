# H5 recovery record

H5 started at 22:37 PST on AC with Low Power Mode off and a quiet
two-slot host. At 22:43 the two runners had completed 11 pairs and the
host sample showed no heavy competing workload. At 22:47:42, media
analysis and video decoding appeared while 22 pairs were complete.
The 22:48:03 recheck also found heavy Spotlight activity. At that point
the only benchmark runners belonged to the original H5 journals.
SIGTERM was sent to those two runners, using their normal signal-aware
shutdown. Their journals closed at the same 22 completed pairs. No
unrelated process was changed.
[First in-run sample](h5-screen-host-during-1.txt) ·
[Contention observation](h5-screen-host-during-2.txt) ·
[Immediate recheck](h5-screen-contention-recheck.txt) ·
[Original timer](h5-match.txt)

| Slot | Completed pairs | Charged launches | Interrupted attempt | Affected pair |
| --- | ---: | ---: | ---: | ---: |
| 1 | 12 | 26 | 26 | 13 |
| 2 | 10 | 22 | 22 | 11 |

The paired complete prefix accounts for 44 games. Both journals
recorded an interruption after one played color of the affected pair.
All four superseded launches stay charged. Both slots reported zero
engine faults. No tally was inspected for a decision. The original
phase used 1,201.08 CPU-seconds and 662.51 occupied host-seconds.

Resume each original slot only on a quiet native preflight, using
`increment -resume -dir DIRECTORY` and the frozen runner. The runner
will replay both colors of each incomplete pair before scheduling
remaining families. Independent replay will cover all counted games
after the full fixed sample completes. The original journals remain
under `tmp/v2-stage-4b/h5-screen` and will form the single canonical
archive for the completed sample.
