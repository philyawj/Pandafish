# Root-scout confirmation recovery

The original two-slot run encountered sustained macOS media analysis
and video decoder activity. Consecutive host samples showed media
analysis above one core. Both slot runners received an interrupt and
completed their journal recovery paths. The hardware remained on AC.
The same frozen manifests and per-slot budgets govern the resume.
[Confirmation plan](s2-confirmation-plan.json)

| Slot | Complete pairs retained | Charged starts | Superseded starts |
| --- | ---: | ---: | ---: |
| 1 | 25 | 51 | 1 |
| 2 | 26 | 54 | 2 |

There were zero engine faults at the interruption. The initial launcher
recorded 1,579.73 host-seconds and 2,844.45 aggregate CPU-seconds. The
pause duration is separate from occupied match time.

| Slot | Original manifest SHA-256 |
| --- | --- |
| 1 | `2c4294ddfb76a1518e35a5a6cb97ab8edf15f2df85fc47fb9b2555678cf24994` |
| 2 | `ceb85251df47c4c6e002542d223331362478ba53ca4fdeee83761671ba2a29cb` |

Resume each original `tmp/v2-stage-5/s2-confirmation/slot-N` directory
with `qualified-runner increment -resume -dir DIRECTORY` after a
quiet-host check. Retain the 51 complete pairs and add all attempts
needed to finish the originally scheduled 128 pairs. Independently
replay and aggregate after both slots complete.

## Second interruption

Both slots resumed after quiet-host checks and verified the same
manifests. Later snapshots measured sustained Spotlight activity
above one core. The original runners paused again after 541 additional
occupied host-seconds. The replay input remained the original fixed
sample.

| Slot | Complete pairs retained | Charged starts | Cumulative superseded starts |
| --- | ---: | ---: | ---: |
| 1 | 33 | 68 | 2 |
| 2 | 35 | 74 | 4 |

The total at the second pause was 68 complete pairs, 142 starts and
zero engine faults. After a new quiet AC preflight, the same two slots
resumed to finish the remaining 60 pairs. All six superseded starts
remain charged. The long idle hold stays outside occupied benchmark
time.

Both original slots completed this resume. Slot 1 used 130 starts
and slot 2 used 132. Independent replay covered 128 games in each
slot. Both source manifests still match the recorded digests. The
total is 262 competitive starts, including the six superseded starts,
and 256 independent replays. [Completed evidence](s2-confirmation)
