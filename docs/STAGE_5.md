# Pandafish v2 Stage 5 checkpoint

**Stage 5 is in progress.** The entry source and binary hashes reproduce
the qualified H5 playing engine, original v1.0 and qualified native
tournament runner. PR #48 and remote main match at the Stage 4B merge.
The charged entry debit is 6.823 CPU-hours, 4.012 benchmark host-hours
and 2,484 starts. The Stage 6 ciphertext commitment matches.
[Entry identities](../tools/research/validation/v2-stage-5/ENTRY.md)
· [Prospective plan](../tools/research/validation/v2-stage-5/PLAN.md)
· [Strength register](../tools/research/validation/v2-stage-5/STRENGTH.md)

The new UCI worker switches to a hit-relative clock in place and reports
validated replies from completed root lines. It holds depth-limited
work until hit or stop. The controller retains the single publication
right and joins both running and parked workers on replacement and exit.
An interrupted search can publish its last completed legal result on
an applicable stop. The playing search retains the H5 policy.
[Engine behavior](ENGINE.md#v2-pondering-plan)

Focused normal and race checks passed. Deterministic tests exercise
active continuation and both colors at every remaining clock from 0
through 10 ms, with and without increment. Fixed-depth UCI comparison
against H5 matched seven ordinary moves, scores and work signatures.
The initial offline client run completed its hit/miss/reconnect cases
and exposed a fixture shutdown issue. Sending the account-stream
keepalive after the wrapper's signal handler marks shutdown fixed the
fixture and let the actual wrapper exit cleanly.

The initial latency run exceeded the 50 ms unloaded targets. The revised
worker gives protocol goroutines a scheduling opportunity during deep
speculative work. Both traced and untraced native latency runs pass.
The revised binary passed the 3+2 and 5+0.05 fixtures for both colors
with pondering on and off. The pinned client qualified with hit, miss,
reconnect and teardown. Across three alternating 1,145-position batches,
ordinary moves, scores, completed depths and nodes matched H5. The median
search-time ratio was 1.010, within the prospective regression gate.
[Pondering evidence](../tools/research/validation/v2-stage-5/PONDER.md)

S1 guarded null pruning scored 46.09% over 64 games against H5.
S2 root-only scouts scored 57.03% in its 64-game screen and 50.98%
in the independent 256-game confirmation. Both playing changes stay
outside the integrated candidate. All 384 counted marginal games
independently replayed. The confirmation recovered from media analysis
and Spotlight on the original manifests, charging six superseded
starts. The integrated candidate retains H5's playing policy with
qualified default-disabled pondering. Independent prequalification
against original v1.0 is the remaining competitive gate. The Stage 6
schedule stays sealed and unplayed.
[Research results](../tools/research/validation/v2-stage-5/STRENGTH.md)
· [Recovery](../tools/research/validation/v2-stage-5/S2_RECOVERY.md)

The two clean candidate builds reproduced the native and Linux ARM64
hashes. The integrated schedule has its own frozen plan. Native media
analysis and video decoding exceeded the quiet-host preflight at
dispatch, so the integrated sample is waiting for stable conditions.
Stage debit through marginal research is 2.895 CPU-hours, 1.649
benchmark host-hours and 902 charged starts.
[Candidate identities](../tools/research/validation/v2-stage-5/CANDIDATE.md)
· [Integrated plan](../tools/research/validation/v2-stage-5/integrated-plan.json)
· [Entry ledger](../tools/research/validation/v2-stage-5/integrated-entry-ledger.json)
