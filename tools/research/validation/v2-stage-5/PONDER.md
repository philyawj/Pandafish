# Stage 5 pondering evidence

The tested H5 integration is playing source `f316477032f50615a445d3f40203fe8b895ebc07`.
Its Darwin ARM64 executable SHA-256 is
`20b950cb52a12376799162af1b05242a597d47c69f2cd91304166fa1a068932b`.
The search worker owns the stack, nodes, root ordering, repetition state,
quiet history and table throughout a ponder hit. The controller closes
one synchronized hit channel with the receipt timestamp. A depth-limited
worker parks on that channel or cancellation and produces one result.
[Implementation and UCI lifecycle](../../../../docs/ENGINE.md#v2-pondering-plan)

The deterministic active hit kept generation 1, advanced from completed
depth 1 and 23 visited nodes to depth 3 and 832 nodes, and matched ordinary
fixed work. Controlled hits exercised White and Black at every remaining
clock from 0 to 10 ms with 0 and 5 ms increment. An already expired budget
released the completed result or a legal restricted fallback. Additional
cases cover terminal positions, reply provenance, automatic repetition,
en passant, promotion, castling, replacement, repeated commands and
teardown. The seeded normal and race wire tests ran 1,000 cases each.
[Focused records](feature-native/functional.txt)

## Native M2 safety

The first traced latency run exceeded the unloaded p99 target, with
50.09 ms ping and 64.33 ms stop. The longest trace intervals inside the
engine were approximately 14.4 ms. The revised worker cooperatively
reschedules once per 1,024 speculative nodes to give protocol goroutines
a turn on the single-processor Go profile. Both traced and untraced
rechecks met the unloaded and one-competitor targets. The whole
write-to-read interval includes both processes and host scheduling.
[Initial receipt and raw wire](feature-initial)

| Lane | Ping p99 / max | Stop p99 / max |
| --- | ---: | ---: |
| Unloaded, production trace off | 11.40 / 13.03 ms | 8.35 / 14.64 ms |
| One defined competitor, trace off | 4.82 / 4.82 ms | 0.89 / 0.95 ms |
| Unloaded, trace on | 14.06 / 14.60 ms | 13.66 / 14.84 ms |
| One defined competitor, trace on | 4.46 / 4.58 ms | 0.85 / 0.93 ms |

Each lane includes 200 pings and 200 stops. A separately running
single-processor engine supplies the competitor. Idle and parked samples
used zero measurable CPU over approximately ten seconds each. Active
search used 99.93% of one core. RSS peaked at 12,960 KiB in these samples.

All eight 3+2 and 5+0.05 fixture prefixes with both colors and both
ponder settings passed independent Stockfish legality and clock checks.
The 56 measured engine turns include 14 hits and ten drained misses,
with zero flags. The smallest pre-increment margins were 157.09 s at
3+2 and 3.70 s at 5+0.05. The largest responses were 7.495 s and
199.03 ms. The real-clock qualification covers these practical lanes.
The historical 80 ms + 5 ms profile remains outside qualification.
Its repeated flags occurred with approximately 12–13 ms left, below
some measured host-and-protocol tails. The traces support a scheduling
and transport risk at those margins. They cannot identify the exact
cause of each historical flag.
[Native timing and wire](feature-native)
· [Stage 2 stress evidence](../v2-stage-2/m2-qualification/README.md)

## Pinned actual client

The offline fixture exercised lichess-bot
`baa2b7e78320b99125a91c2b1805bb7a5c4fb6ea` and chess 1.11.2 on
Python 3.12.4. The client suppressed first-turn pondering, received a
legal normal reply, and then ran clocked `go ponder` and `ponderhit`.
The hit trace records generation 3 at depth 2 and 1,024 nodes,
then completes depth 7 with 408,542 nodes. It records 2.37 ms of
speculative time and 336.85 ms charged after receipt.

A synthetic stream disconnection forced reconnect with a different
legal reply. The actual client stopped and drained the predicted board,
replaced it with the real history, and sent the appropriate clocks.
The final game engine quit cleanly. The ponder-off control completed
without a speculative command. Stockfish independently replayed all
ten submitted or supplied plies across both fixtures.

The initial sandbox denied the loopback bind. The first running service
exposed a missing standard-variant fixture setting. The next run
completed the move cases and identified a shutdown wait for the
account-stream keepalive. The revised fixture delivers that keepalive
after the client's signal handler marks shutdown. A concurrent check
later reached the fixture's ten-second response watchdog during the
client's first ten-second search. The fixture now leaves time for
startup and its full search allowance. The final exact binary completed
both cases, including process exit.
[Offline client receipts and wire](client)
