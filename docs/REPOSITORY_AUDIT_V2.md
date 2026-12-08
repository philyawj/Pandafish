# Pandafish v2.0 repository audit

Stage 1 inspected Pandafish `27a34937c2aaee23d6e22bf60cee9b0075c16ad6`,
the commit shared by local `main`, GitHub `main` and the peeled v1.0 tag.
Source observations below describe that checkout. Numbers from earlier
experiments describe their recorded workloads and binaries. Stage 1 collected
no new strength, latency, throughput or memory measurements. See the
[handoff](RESEARCH_CHECKPOINT.md) and [charter](../PANDAFISH_V2_ROADMAP.md).

## Engine, rules and working state

| Area | Verified from the v1.0 checkout | Implication for v2 |
| --- | --- | --- |
| Search | One worker, iterative deepening to depth 64, fail-soft alpha-beta with interior PVS scouts and re-search, prior root winner first, stable ordering with legal TT hints, tactical captures/promotions and two quiet killers per ply. The root proves one best move and retains the last completed iteration, with a random legal fallback. No deployed LMR, null pruning, aspiration or scored quiet history. [Search](../search.go) · [Iterations](../iterative.go) · [Move picker](../main_move_picker.go) | Start with an additive ordering hypothesis. Preserve the ordering tie policy and distinction between a scout bound and exact value in exact-work changes. Fallback can vary at tiny budgets and must be measured separately. |
| Quiescence | Bounded capture/promotion searches, stand-pat outside check, all legal evasions in check and SEE filtering of ordinary losing captures. Check, promotion and forced-defense exceptions preserve eligibility. Protected queen-contact mate selection verifies actual defenses, with one event per path and a two-ply entry requirement. A final forced-evasion cap returns static evaluation. [Search](../search.go) · [SEE](../exchange_bits.go) · [Contact defense](../contact_threat.go) | Preserve adverse tactical and mate controls. An extra class of checks or speculative static cut changes search work and policy. |
| Evaluation | Exact bitboard material/placement kernel with minor centralization, pawn placement, seventh-rank rook bonus and material-dependent king interpolation. Scores in centipawns. No structural pawn features, separate mobility or broad attack/shelter model. [Evaluation](../evaluation.go) · [Kernel](../evaluation_kernel.go) | Feature counts, phase scaling and hot-path allocation must be measurable. The existing tapered king term can coexist with a small new term. |
| Rules and representation | Standard chess through a local replacement of corentings/chess/v2 v2.6.1. Bitboards plus mailbox, special moves, FEN/PGN and legal move generation; additive tactical/quiet and evasion generation, search child transitions, virtual move tags and incremental hashing. Search copies state into per-ply child cells and reuses move storage. General game methods remain available. [Module](../go.mod) · [Backend](CHESS_SEARCH_BACKEND.md) · [Fork notes](../third_party/chess/PANDAFISH.md) | Keep this boundary. Local replacement bytes need Git/tree identity. Independently test effective en passant, castling, promotion, pins, child FEN/hash and repetition-relevant transitions. |
| Draw rules | Main search and quiescence account for supplied history plus the search path, with mate precedence. No separate 50/75-move or dead-position engine search scoring; the library's game rules and runner's automatic claim policy differ from the search heuristic. A FEN alone lacks earlier repetition history. [Search](../search.go) · [Repetition](../repetition.go) · [Game rules](../third_party/chess/game.go) · [Earlier draw experiments](RESEARCH_V024.md#preserved-move-count-contract) | Qualify external game outcomes and document claim policy. Investigate reproducible correctness defects separately. UCI exposes no draw-claim action. Prior attempts failed their original strength gate. |
| TT and state | Fixed direct-index 65,536 score entries plus 65,536 board-only move hints, roughly 2 MiB and 1 MiB. Scores require a matching depth, repetition fingerprint and halfmove clock. Bounds and mate-distance encoding are tracked. Earlier unreachable history after pawn moves/captures is excluded from score identity; hints can cross draw contexts and are matched against legal moves. Score/hint storage belongs to the game, cleared on new game, and accessed by a single joined worker; killers and buffers work within a search. [Table](../transposition.go) · [Position state](../search_position.go) · [Repetition](../repetition.go) · [Controller](../main.go) | Keep score keys and bound correctness. Broader reuse or TT restructuring needs a measured collision/cost opportunity and history-sensitive controls. |
| UCI and time | A reader goroutine sends commands to the output-owning controller; one search goroutine returns its final result. Supports startpos/FEN with move histories, depth, movetime, clocks/increments, movestogo, searchmoves, infinite, stop and responsive isready during search. No advertised options or node cap. Clock allocation reserves up to 10 ms, divides by horizon (30 default), adds a bounded 75% increment and caps at half usable time; a further reserve and soft limit apply. Replacement, new game and quit cancel and join. [Controller](../main.go) · [Limits](../limits.go) · [Engine guide](ENGINE.md) | Measure UCI-response tails and short-clock fallback on native hardware. Keep fixed-depth diagnostics until comparable node limits exist. |
| Pondering | Explicit `go ponder` runs the regular worker without a move deadline and holds completion. `ponderhit` cancels and joins, discards the completed result, then starts a new timed worker at depth one. Game TT may be warm, but per-search work is rebuilt. There is no Ponder option or reply suffix; reported PV has one move. [Controller](../main.go) · [Iterations](../iterative.go) · [Reporting](../reporting.go) | Stage 2 isolates session ownership and adds parity fixtures. Stage 5 delivers persistent hit transition, legal reply tracking and independent qualification. See [the implementation plan](ENGINE.md#v2-pondering-plan). |

### Go cost, correctness and portability

- Released exact-work changes already specialize legal generation, avoid generic
  position allocations, use bitboard evaluation/SEE and improve stable ordering
  and child state. The v0.23 coordinated state kernel saved 14.142% on its
  declared warm batches and passed a narrow 51% historical direct gate. The
  v0.24 compact-search prototype saved 8.162% on exact work and failed at 46%
  head-to-head. Exact-work time and equal-clock strength address different
  questions. [Backend history](CHESS_SEARCH_BACKEND.md) ·
  [v0.20 legality](RESEARCH_V020.md) · [v0.22 kernel](RESEARCH_V022.md) ·
  [v0.23 kernel](RESEARCH_V023.md) · [v0.24 investigations](RESEARCH_V024.md)
- Profile the current engine before touching state layout. Run native
  fixed-depth batches with `-benchmem` and separately collect CPU/heap
  profiles with pprof. Report bytes and allocations per request, alloc-space
  versus live heap, sampled RSS, GC and latency tails on timed work.
  Use escape diagnostics and disassembly only for a measured hotspot.
  Check buffer growth, Move size/copies, recursion/stack and cancellation
  overhead before considering state-layout changes. A compact direct attack
  query merits work only when it hits the measured current Go path. Test
  ARM64 and x64 effects separately. [Go diagnostics](https://go.dev/doc/diagnostics) ·
  [Go GC guide](https://go.dev/doc/gc-guide) ·
  [Historical move sizing](../tools/benchmark/research/v0.24-compact-moves-opportunity/README.md)
- Existing tests cover legal search transitions, start-position perft,
  selective generation, language policy, oracle-driven special cases,
  history-sensitive warm TT, exchange, mate, time budgets, stop/quit
  and held results. Same-backend invariant tests pair well with independent
  archived vectors and a fresh pinned oracle. The 596-case oracle is opt-in
  and previous legal PGN replay is historical. Stage 2 must demonstrate the
  oracle inputs, independent replay and rule endings for the new lane.
  [Oracle hook](../research_independent_oracle_test.go) ·
  [Backend tests](../third_party/chess/) · [UCI tests](../uci_test.go) ·
  [v1.0 validation](../tools/research/v1.0-validation.md)
- There are two Go modules, root and `third_party/chess`; normal, race and
  vet coverage is explicit in each. Go 1.25.0 is the declared minimum and the
  Stage 1 host uses it on darwin/arm64. The release recipe cross-builds six
  macOS, Linux and Windows amd64/arm64 targets with CGO off; native release
  evidence covers Apple Silicon. No tracked GitHub Actions workflow was
  present at the audited commit. Stage 6 reports hosted checks only if
  observed, and a native Linux ARM64 Pi check needs owner-approved hardware.
  [Contributor checks](../CONTRIBUTING.md) · [Release workflow](../RELEASING.md) ·
  [v1.0 build manifest](https://github.com/philyawj/Pandafish/releases/download/v1.0/build-manifest.json)

### Native Go runner and research infrastructure

| Existing behavior | Stage 2 priority |
| --- | --- |
| Snapshots and hashes each engine after copying it; captures UCI identity and checks requested opponent options against advertisements. Child processes start per game; direct children are killed and reaped; wall deadlines cover writes as well as replies. [Runner](../tools/benchmark/main.go) · [Transport](../tools/benchmark/uci.go) | Bound every startup/read/write and cleanup path, capture stderr and scanner errors, verify configured options and child identity for both engines, including unsupported v1.0 options. Record results of graceful quit then kill/reap fallback, including descendant cleanup on supported hosts. Correlate response timestamps with generation/request and reject malformed, unsolicited or duplicate results. |
| Reverses colors on identical startpos histories; game order always starts candidate-White and cycles the opening file modulo length. Existing concurrent scheduling overlaps matchups rather than distributing one matchup among balanced game slots. [Scheduler](../tools/benchmark/workflow.go) | Freeze unique family/pair IDs and explicit colors. Reject duplicates, shortage and invalid starts. Randomize deterministically, balance order/slots, and validate phase isolation. Keep the historical fixed-movetime lane intact. |
| Uses `go movetime 100` plus 50 ms default grace; records elapsed attempt times. Applies current available draw claims and library game endings; a 400-ply cap yields unfinished games. [Timing guide](../tools/benchmark/README.md#timing-and-game-rules) | True increment clocks with monotonic command-to-reply intervals, pre-increment flagging, zero competitive grace, per-move audit, and independent ending replay. Maintain a job watchdog, treat unresolved games as incomplete, and retain all faults. |
| Writes matchup PGNs, syncs every pair and atomically saves a summary at matchup boundaries; starts a new run on retry and has no automatic pair resume. Runner and engine share a rules library. [Scheduler](../tools/benchmark/workflow.go) · [Storage](EVIDENCE_STORAGE.md) | Save durable starts and complete-pair checkpoints incrementally. Resume the same immutable manifest with attempts and budgets reconciled, replay an interrupted pair only, and retain its original records. Validate against external rules/known perft, with independent completeness, scoring and clock reconstruction. |
| Reports W/D/L, unfinisheds, forfeits and possible-score bounds. Historical direct gate requires above 50% with unfinished counted against it and no forfeits. Legacy bounds express unfinished-game scenarios. [Scoring](../tools/benchmark/main.go) · [Gate](../tools/benchmark/workflow.go) | Add five complete-pair bins and a fixed-sample pair interval to the existing Go analysis/reporting path. Keep historical schemas readable. The [v2 protocol](../tools/benchmark/README.md#v2-qualification-protocol) defines the new decision rule. |

The existing Go `validation-plan`, `workflow`, `snapshot`, `replay`,
`warm-plan`, `choices`, `depth-review`, `generate`, `games`, `inventory` and
`audit` cover deterministic execution and much of the evidence lifecycle.
Generated 16-family diagnostic roots serve position study; independent
competitive opening allocation has a different unit and requirements.
Extend existing commands at the smallest suitable boundary. The v1.0 pause,
legacy three-opponent screen and stop-before-commit convention are now
qualified by scoped v2 owner authorization. No tracked nested AGENTS.md was
found. [Tooling map](RESEARCH_TOOLING.md) · [Workflow](RESEARCH_WORKFLOW.md)

## Transfer evidence and ranking

The clean local Pandamizu checkout is `1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe`
(v1.0). The tested RC1 is `49546cfe8dd2a27d693b3b059c94afd940f39202` and its
frozen 4C playing source is `02a206b81d8e11ca99d387a11b819de8dca05c04`.
Use the revision-pinned [experiment register](https://github.com/philyawj/Pandamizu/blob/1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe/docs/EXPERIMENTS.md),
[protocol](https://github.com/philyawj/Pandamizu/blob/1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe/docs/BENCHMARKING.md),
[UCI qualification](https://github.com/philyawj/Pandamizu/blob/1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe/docs/UCI.md),
[handoff](https://github.com/philyawj/Pandamizu/blob/1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe/docs/HANDOFF.md)
and [release record](https://github.com/philyawj/Pandamizu/blob/1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe/docs/RELEASE.md).
Each accepted experiment used its recorded immediate parent. The estimates
cannot be added across trials or projected onto Pandafish.

| Priority / experiment | Evidence and proposed transfer | Expected benefit · correctness risk · implementation / validation cost · fit |
| --- | --- | --- |
| 1 · positive quiet cutoff history, conditional Stage 3 | S4-H1 confirmed 56.35% at 10+0.1, 240 pairs, paired 95% 52.71–59.90%. Pandafish already has killers and previously rejected positive/signed history on native gates. Inspect quiet-cutoff opportunity and adverse old witnesses on the accepted state kernel. Require a changed hypothesis such as cheap quiet-only tie ordering after TT/killers and explicit search-scoped saturation/lifetime. Retire the idea if current measurements provide no new rationale. [Pandafish history attempts](RESEARCH_V022.md) | Medium · low/medium · low/high · high |
| 2 · guarded quiet LMR, Stage 3 | S4-L1 crossed its independent SPRT after 67 pairs at 65.30%. Prior Pandafish v0.15 stack and v0.23 quiet-count scouts were held (57% direct, adverse 45% Skill 3 in v0.23). Measure late quiet PVS work on the new accepted parent. Preserve first quiet, checks, evasions, promotions, mate bands and TT proof depth. Require full-depth re-search for improvements and isolated tactical/endgame parity controls. [v0.15 selective search](../tools/benchmark/research/v0.15-selective-search/README.md) · [v0.23 scouts](RESEARCH_V023.md) | High · high · medium/high · high after opportunity check |
| 3 · one small tapered pawn term, Stage 4 | S4-P1 crossed after 121 pairs at 60.12%. Pandafish's prior contextual pawn prototype regressed short-budget choice and broader fitted models failed to transfer. Start with a measurable failure class and bounded, rank/phase-aware passed-pawn term or structure term, with symmetry, mirrored colors, endgames and cost checks. Existing bitboard kernel offers a cheap place to count. Keep weights frozen for confirmation. [Earlier pawn attempt](RESEARCH_V023.md) · [Failed fitting](RESEARCH_V019.md) | Medium/high · low · medium/high · high |
| 4 · pawn-safe mobility, Stage 4 | S4B-M1 crossed after 66 pairs at 71.21%, with 21.9% lower median reported screening NPS. Cost and selection quality both matter. Use a small pseudo-attack count with pawn-safe exclusions only after profiling and activation measurements. Pandafish's older combined positional/phase and piece-safety studies justify adverse controls. [Evaluation research](HISTORY.md) · [v0.23 evaluation](RESEARCH_V023.md) | Medium/high · low/medium · medium/high · high if cheap |
| Parallel evidence track · exact-work hotspot, Stage 3 | Pandamizu's S4-QW and S4C-E1 preserved sampled work; compact slide arithmetic saved 12.6% at depth six and 9.8% at a node limit on M2. Pandafish already specializes move legality, SEE and cached state. Test portability and independent attack equality if a current profile identifies the same hotspot. Broad backend replacement or re-running the discarded compact search has weak justification. [Local backend](CHESS_SEARCH_BACKEND.md) · [Past opportunity studies](RESEARCH_V024.md) | Conditional medium · medium/high · medium/medium · conditional |
| Deferred · guarded null probes and broader selective work, Stage 5 at earliest | S4-N1 crossed after 171 pairs at 57.75%, on the accepted history/LMR/pawn stack. Pandafish's verified null delivered 9.89% fewer nodes and 0.110% slower elapsed; full-opponent-ply null found only 5.01% fewer nodes. New evidence must show cheap opportunities after other changes. Protect zugzwang, playable EP, repetition barrier, mate and TT bounds. Aspiration had an adverse Pandamizu confirmation and a prior Pandafish failure. [v0.22 research](RESEARCH_V022.md) · [v0.23 research](RESEARCH_V023.md) | Conditional · high · medium/high · conditional |

Pandamizu's king shelter and coordinated king pressure were inconclusive at cap,
and continuation ordering crossed its rejection boundary. Signed history also
remained inconclusive. The adaptive-clock pilot finished 7/5/12 with broad
uncertainty. Style and later root/evaluation studies stopped before independent
noninferiority when activation or quality gates failed. Transfer the discipline
of stopping after bounded misses, independent confirmation, exact-work
signatures and adverse-case retention. Defer personality, broad king tuning,
parallel search, Chess960 and NNUE. Pandafish's capstone is its own qualified
engine and default-disabled pondering.

Pandamizu RC1 independently cleared two held-out predecessor comparisons at
10+0.1 using 192 distinct families per opponent, zero grace, fresh processes
and multiplicity-adjusted intervals. Reported scores were 92.97% vs v1.0
Pandafish and 78.13% vs cp10 Pandatran. A documented 917-second host sleep
invalidated unfinished work; the team retained 73 complete pairs, resumed the
frozen schedule, and charged interrupted starts. Final publication used an
identity-only rebuild, normalized fixed-work and client parity, native
protocol stress, contention and sustained checks, plus honest cross-build
limits. For Pandafish, transfer the single-primary holdout, recovery,
credential-free wrapper and source/artifact boundary practices.

Pandatran's clean local documentation is
`9e7c4e976be2e3f3ba96eb03fcf416cc13f181b1`; its v1.0 tag peels to
`54c1551b95ebe9780078a90d17fbc896c64731f9`. The tested cp10 binary was based on
`be79ccd44fe89756647182ce1f85f72c1d5f5420`, SHA-256
`d43220c05a75e8ff7a9968446efc4bd41a5a4355801d0fbcc5cad09b721d219b`.
The staged-quiescence binary confirmed over the frozen Pandafish release on
M2 at 5+0.05 (64 pairs, 77.0%, 95% 70.7–83.2%) and a separate 10+0.1
(40 pairs, 85.0%, 95% 79.4–90.6%). Independent replay, strict clocks, RSS
and recovery policy provide a useful reference. Its fixed-work move generation
and hot-path engineering motivate measurement; Pandafish already stages
quiescence. Use cp10 as an optional pinned anchor where informative.
Pandatran's staged quiescence kept 899,001 nodes and cut median fixed-depth
time by 60.3% against its frozen history build. Its small development screens
had wide uncertainty. The signed-history build improved fixed-depth work
but scored 41.7% against its parent at the longer clock on six development
pairs. The later guarded exchange retest scored 52.0%, paired 95%
45.7–58.2%, and was held. Pin-aware full-list legality missed its timing
gate. A narrower early legal-existence exit passed later development checks
and stayed outside the frozen release. These records support profiling the
specific hot operation and confirming at a second control before drawing
general conclusions. Pandafish already has a legal-existence query.
The published records identify local-only raw archives, which Stage 1 did not
reproduce.
[Confirmation](https://github.com/philyawj/Pandatran/blob/9e7c4e976be2e3f3ba96eb03fcf416cc13f181b1/benchmarks/CONFIRMATION.md) ·
[Development benchmark evidence](https://github.com/philyawj/Pandatran/blob/9e7c4e976be2e3f3ba96eb03fcf416cc13f181b1/benchmarks/README.md) ·
[Stockfish ladder](https://github.com/philyawj/Pandatran/blob/9e7c4e976be2e3f3ba96eb03fcf416cc13f181b1/benchmarks/STOCKFISH.md)
