# Direct v1.0 comparison recovery

The fixed direct sample dispatched after two quiet preflight observations
at 00:26 PST. At 01:12 a short media spike dropped below the contention
threshold on recheck. The observation at 01:13:43 found sustained media
analysis and video decoding. At 01:13:53 the recheck showed 91.3% media
analysis and 67.8% decoding. The second slot had finished all 48 pairs.
Only the verified slot 1 tournament runner received SIGTERM. Host
measurements and completed-pair counts governed the recovery decision.
[Dispatch preflight](direct-v1-host-preflight-2.txt) ·
[First observation](direct-v1-host-during-29.txt) · [First recheck](direct-v1-host-recheck-29.txt) ·
[Persistent load](direct-v1-host-during-30.txt) · [Persistent recheck](direct-v1-host-recheck-30.txt) ·
[Original dispatch timer](direct-v1-match.txt)

| Slot | Completed pairs | Charged launches | Interrupted attempt | Incomplete pair |
| --- | ---: | ---: | ---: | ---: |
| 1 | 47 | 96 | 96 | 48 |
| 2 | 48 | 96 | — | — |

Slot 1 attempt 96 carries the `interrupted` ending. Attempt 95 is its
other color in the same incomplete pair. Both remain charged as
superseded attempts. The first dispatch used 5,060.47 CPU-seconds and
2,871.50 occupied host-seconds. The original slot 1 journal resumed at
01:23 after two quiet preflights and completed pair 48 in attempts 97
and 98. The 95 earlier pairs and the reference and candidate snapshots
were preserved. Both full slot journals independently replayed.
[Resumption preflight](direct-v1-resume-1-preflight-2.txt) ·
[Resumption timer](direct-v1-resume-1-slot-1.txt) · [Final decision](DIRECT_DECISION.md)
