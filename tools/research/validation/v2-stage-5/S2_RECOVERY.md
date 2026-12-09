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
