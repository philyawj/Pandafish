# Engine behavior and limits

Pandafish v2.0 implements standard chess and UCI with one search worker,
history-based move ordering, guarded reductions and contextual tapered
evaluation. The first sections preserve the v1.0 architecture description.
The [Stage 4B playing baseline](#independently-qualified-stage-4b-playing-baseline)
and [UCI pondering](#v2-pondering-plan) describe the v2 additions.
The M2 deployment qualification used the natural Go runtime default with
`GOMAXPROCS` unset. [Runtime and clock evidence](STAGE_6.md#sustained-native-runtime-disposition)

The engine code is in `main.go`, `limits.go`, `iterative.go`, `search.go`,
`transposition.go`, `search_context.go`, `search_moves.go`, `main_move_picker.go`,
`killers.go`, `exchange.go`, `exchange_bits.go`, `search_position.go`,
`evaluation.go`, `mate.go`, `repetition.go`, and `contact_threat.go`.
A pinned local copy of [corentings/chess](https://github.com/corentings/chess)
with an additive search API handles chess rules,
including castling, en passant, and promotions. The
[local search-backend note](CHESS_SEARCH_BACKEND.md) explains the v0.17
library replacement, its benefits, maintenance cost and future uses.
The engine assigns values of
1 to pawns, 3 to knights and bishops, 5 to rooks, and 9 to queens. It picks a
legal move by completing successively deeper searches, assuming each side
chooses its best continuation. It keeps the last fully completed result when
time runs out, with a legal fallback if no depth completes. Alpha-beta
pruning skips branches that cannot improve a search result, with captures
searched first to help pruning. A completed search returns one proven best
move with an exact score; it does not enumerate every tied move. Later moves
use a narrow PVS probe and receive a full-window search when needed. The
unsearched emergency fallback is selected randomly from legal root moves.
Checkmate scores above any material advantage, being
checkmated scores below any material disadvantage, and stalemate scores zero.
Shorter forced mates score higher, and longer forced losses score less badly.
Threefold repetition is scored as a draw using supplied game history and the
current search path. Other draw rules have no separate search evaluation. Modest placement scores
encourage central minor pieces, central pawn space, and active rooks on the
seventh rank. King placement blends home-rank safety with endgame activity
according to remaining non-pawn material. These are simple preferences, not
full development, pawn-structure, or king-safety analysis. Internal and UCI
scores use centipawns (100 per pawn).

Each engine process uses a fixed 65,536-entry transposition table (about
2 MiB), plus a separate fixed move-hint table (about 1 MiB). It caches completed
main-search scores at matching depths and tries stored moves first. Board-only
hints can order freshly validated legal moves across different draw contexts;
they never supply scores. Quiet moves that caused a beta cutoff can also be tried
early at the same search ply, after captures/promotions and any cached move.
Two such hints per ply are shared across iterative-deepening passes and reset
for each search. They affect ordering rather than evaluation.
The transposition table persists within a game, clears on `ucinewgame`,
and is never saved to disk. Quiescence scores are not cached. Search still
uses a repetition-count fingerprint to distinguish draw-sensitive score contexts.
After a pawn move or capture, unreachable earlier history is omitted from that
cache identity while draw counts remain intact.
It still has no separate fifty-move draw evaluation.

Quiescence means quietness. At the normal search boundary, it examines
captures and promotions, and all legal escapes when the king is in check.
Away from check it normally generates legal tactical moves directly into reusable
per-ply storage and can keep the current static score instead of making a
capture. This helps avoid counting a captured piece before considering the
recapture. A static exchange estimate skips losing ordinary captures outside
check, while checking captures, promotions, and required evasions remain eligible.
The estimate follows legal least-valuable recaptures on the destination square;
it is a material heuristic and can miss sacrifices with other tactical benefits.
Captures and promotions have a 16-ply safety bound. Required check evasions can
extend for at most four further plies. At that final safety cap, static evaluation
is used even if checks remain, so long tactical sequences can still be missed.


## Protected queen-contact threats in v1.0

A legal quiet queen move adjacent to the king, protected by an attacker pawn,
knight or king, can select a specific mating threat. A hypothetical pass only
selects the threat. Search then considers actual legal defenses and revalidates
the proposed mating move after each defense. Stand-pat is suppressed during this
verification, and defenses are not omitted by the exchange heuristic. One event
per quiescence path is allowed, with two remaining ordinary plies. Capture,
countercheck or another legal response can refute the threat. This bounded
mechanism does not solve every quiet threat. Material/placement values and the
other released search rules remain unchanged. See the
[implementation and limits](../tools/benchmark/research/v0.24-contact-threat/README.md).

## Independently qualified Stage 4B playing baseline

The v2.0 playing engine uses a contextual tapered classical
evaluation. The 24-point phase combines remaining knights, bishops,
rooks and queens. Middlegame and endgame material and placement
terms share this phase with occupancy-dependent bonuses. In
centipawns, the material contributions before placement are
100/120 for pawns, 320/306 for knights, 332/334 for bishops,
505/535 for rooks and 950/970 for queens. The exchange estimate
uses its existing material values.

The evaluator scores supported and passed pawns, charges isolated
and doubled pawns, and gives a bishop pair credit when it covers
both square colors. It counts geometric mobility for knights,
bishops, rooks and queens, filtered by friendly occupancy and
enemy pawn control. Rook files, actual shield pawns and coordinated
pressure near an enemy king with heavy pieces in play add context.
The evaluation uses occupied bitboard geometry with fixed integer
weights and no per-evaluation heap allocation.
[Evaluation details](../tools/research/validation/v2-stage-4b/H2.md)

Each worker tracks successful quiet moves by color and from/to
square. Its stable ordering applies to the remaining quiets after
the table hint, tactical moves and ply hints. At a narrow non-mate
window, a sufficiently late ordinary quiet can be reduced by one
ply outside check and away from sparse or repetition-sensitive
positions. A reduced improvement or mate-band value receives a
full-depth re-search. A reduced fail-low cannot establish a
full-depth upper table bound. The worker uses the existing
draw-sensitive table identity, legal move generator, root time
policy and UCI session ownership.
[Search details](../tools/research/validation/v2-stage-4b/H1.md) ·
[Qualification](STAGE_4B.md)

## UCI commands and time allocation

The engine accepts `position startpos` or `position fen ...`, optionally
followed by `moves ...`. Search accepts `movetime`, `wtime`, `btime`, `winc`,
`binc`, `movestogo`, and `depth` (1 through 64). Times are milliseconds.
`searchmoves` restricts root choices and must come last. A depth-only request
has no time deadline; time and depth limits otherwise apply together.

Bare `go` uses a 100 ms allowance. Explicit `movetime` takes precedence over
clock allocation, capped to the usable side-to-move clock when supplied.
With game clocks, reserve the smaller of 10 ms or 10% of the remaining time, divide the
usable clock by `movestogo` (30 if absent), and add 75% of the increment.
Spending is capped to half the usable clock, so uncredited increment cannot
exhaust the current clock.

Inside the resulting allowance, reserve the smaller of 5 ms or 10% for
scheduling and communication. The search stops starting new iterations at
75% of that hard budget and checks cancellation inside both main search and
quiescence. Scheduling can still affect observed response time; the engine
makes no absolute real-time guarantee.

`isready` remains responsive during search. `stop` returns the last completed
result or legal fallback. Position changes, new games, and replacement
searches cancel old work. `go infinite` holds its result until `stop`.
`go ponder` searches the supplied predicted position immediately. It
holds a completed result until `ponderhit` or `stop`. A hit switches the
same worker to the supplied clock and increment, using command receipt as
the start of ordinary time. Completed depth, root order, history, nodes
and table access carry through the hit. A worker already at its depth
limit parks on a channel and releases the held result on hit. A ponder
request that also specifies `infinite` continues to await `stop`.

`option name Ponder type check default false` advertises client support.
Setting it is a client hint. Only an explicit `go ponder` starts
speculative work. The engine can send `bestmove MOVE ponder REPLY` from a
completed search. The reply is carried by the searched root child and
checked against the actual game after applying MOVE. A fallback or
transposition-table cutoff cannot supply a reply. Pondering remains
disabled in the example configuration.

Invalid recognized search limits produce an `info string` error; unknown
commands and unsupported engine options are ignored.

## v2 pondering plan

Stage 2 established search-session ownership under the existing
controller. Stage 5 adds a hit-aware clock and verified two-ply reply
reporting to the same worker and rules backend. Controller serialization
and worker joins protect mutable caches.

| Transition | Go behavior |
| --- | --- |
| UCI handshake / setoption | Advertise `option name Ponder type check default false`. Accept the setting without launching speculative work. Start pondering only on explicit `go ponder`, including for a protocol-capable caller that did not set the hint. No unsolicited work in the default client path. |
| Start the request | Controller snapshots the supplied root and full repetition history including the predicted move. One worker owns the position caches, game TT, mutable search data, per-ply state, nodes and completed result. Give each request a generation and one publication right. Keep the controller as sole stdout/protocol owner. |
| Search / finish before hit | Perform actual iterative work on the supplied board without charging the engine clock. Park when the request's depth/work bound or terminal position finishes. Hold the latest legal result and remain ready for hit or stop, with no busy polling and no bestmove released. Keep a depth cap and one worker even without a deadline. |
| Hit | Publish a synchronized hit event carrying a monotonic receipt timestamp and immutable ordinary budget derived from the supplied clock/increments. The worker observes it at iteration and node stop boundaries. Keep the same active generation, stack if live, root order, completed iteration, nodes and TT. Set soft/hard cutoffs relative to hit receipt, including handling the event after the time already ran out. Release a completed held result promptly when no further work is allowed. Apply a valid depth or infinite limit concurrently with the ordinary clock rules. |
| Stop / miss | Cancel and drain exactly one active reply for the predicted board on explicit `stop` before or after hit. The client's miss path explicitly stops/drains, supplies actual history and starts a new generation. Superseding position/newgame/go preserves existing silent-cancellation behavior and suppresses stale output. Join before reusing cache access; clear game state on new game as today. A stray hit or repeated stop is harmless. |
| Quit / EOF | Cancel, wake any parked worker, join and exit promptly. Suppress unfinished output on teardown, consistent with the current interface. Cover input reader cleanup with pipe/EOF tests and subprocess checks. |
| Prediction in normal output | Keep a reply from a completed best-move line, with a disciplined two-ply PV or equivalent explicit reply path. Reapply the selected move and validate the predicted opponent reply independently against legal moves from the child board and supplied history. Omit the suffix at terminal positions or when no valid continuation is known. A TT bound or interrupted iteration alone cannot supply a prediction. Output `bestmove MOVE ponder REPLY` when qualified. |

Use a single synchronization boundary for publishing hit state. Mutable search
fields remain worker-owned, and a completed held result transfers by a
channel. Test that cancellation, natural completion and hit cannot each
publish a reply. Use a deterministic worker observer in Go test fixtures to
prove generation continuity, work before the hit, retained depth/nodes and
post-hit expansion where time permits. A warm TT after a restart cannot pass
that test. Track speculative time and charged time separately in telemetry.
Use stable ordinary depth, score, nodes and move comparisons to identify any
unintended impact from tracking the predicted reply.

### Pondering qualification

- Use raw pipes and scripted Go peers with controlled clocks. Cover hit
  immediately, during an iteration and after parked completion; stop before
  and after hit; miss with disjoint legal moves; terminal and restricted
  root output; legal special-move predictions; repeat hit/stop, replacement,
  new game, ping and quit/EOF. Include bad/unknown options, default-off
  transcripts and seeded randomized command sequences (target 1,000).
  Run normal and race tests. Confirm that no parked sessions or search
  goroutines accumulate and no premature, duplicate or stale bestmove
  reaches the client.
- Use a controlled clock for the boundary between pondering and own-clock
  use, including hit at 0–10 ms remaining with and without increment on both
  colors. Require prompt legal fallback or the completed result and verify
  no pre-hit charge. Use native M2 real-clock smoke at low clocks and 3+2.
  Target p99 ping/stop under 50 ms unloaded and 100 ms with one defined
  CPU-bound competitor. Keep worst observed latency, pre-increment margins
  and faults. Measure parked CPU over 10 seconds (target <1% of a core) and
  report bounded RSS and goroutine counts during the Stage 6 30-minute soak.
  These targets describe the measured tests. Real clock flags fail the
  safety lane pending diagnosis even if latency percentiles meet target.
- Pin the actual external lichess-bot and chess dependency. One inspected
  candidate is lichess-bot `baa2b7e78320b99125a91c2b1805bb7a5c4fb6ea`
  (2026.11.12.1). Use offline event/clock fixtures through the actual
  wrapper with isolated disposable settings, no token and no network.
  Verify the first-turn no-ponder exception, a subsequent legal predicted
  move, wire-level hit, miss stop/drain, reconnect, teardown, and a default
  ponder-off control. Record client and dependency pins, wire logs, case
  IDs, budgets and legality verdict. Keep fixture/orchestration source Go
  and execute the existing client as an optional external validation subject.
  If the real wrapper check cannot run, report it pending at the feature
  gate. [Pinned lichess-bot wrapper](https://github.com/lichess-bot-devs/lichess-bot/blob/baa2b7e78320b99125a91c2b1805bb7a5c4fb6ea/lib/engine_wrapper.py)

Keep all primary strength matches ponder-disabled. Treat local wrapper and
race results as feature qualification. Native Pi runtime and live operation
require separate authorization.
[UCI protocol](https://backscattering.de/chess/uci/) ·
[Pandamizu's qualification design](https://github.com/philyawj/Pandamizu/blob/1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe/docs/UCI.md#ponder-state-transitions)
