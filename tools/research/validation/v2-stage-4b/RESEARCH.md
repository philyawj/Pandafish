# Comparative search and evaluation research

## Reference engines and experimental transfer

**Pandamizu.** The reference is the clean v1.0 checkout at
`1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe`. Session 2 froze a
bitboard rules/search core with incremental state. Session 3's exchange
ordering and aspiration work showed that a narrower window or more
knowledgeable tactical priority can cost more re-search or SEE work than
it saves. Session 4's positive cutoff history confirmed 56.35% on
240 pairs. Guarded LMR crossed its SPRT at 65.30% on 67 pairs. Cached
tapered pawn structure and guarded null crossed at 60.12% and 57.75% on
their separate immediate parents. Pawn-safe mobility then crossed at
71.21% on 66 pairs despite lower NPS. The reverse-futility screen missed
at 48.44% despite a depth increase. Signed history remained inconclusive,
and threshold capture staging provided no promotion. Coordinated king
pressure and minor complementarity were inconclusive at their caps.
Continuation ordering failed confirmation. The exact-work slider
restructure reduced fixed-work time and survived the integrated baseline.
Sessions 5, 5B and 5C retained neutral play after time/style and broader
activity experiments lacked sufficient evidence. Session 6 independently
scored 92.97% against v1.0 Pandafish and 78.13% against Pandatran.
Those opponent and selected-parent results come from different samples.
[Experiment register](https://github.com/philyawj/Pandamizu/blob/1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe/docs/EXPERIMENTS.md) ·
[Handoff](https://github.com/philyawj/Pandamizu/blob/1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe/docs/HANDOFF.md)

The selected Pandamizu implementation modifies one board with a saved
state, updates material and placement incrementally, caches pawn terms,
and recomputes mobility from occupied slider geometry. Its main search
can reuse sufficient-depth history-qualified TT entries in null windows.
The null move uses a guarded speculative subtree and a real search for
deeper verification. Quiescence separates the terminal probe from added
tactical work. Pandafish copies a board into reusable per-ply cells,
recomputes static values, uses equal-depth score entries, and invokes
extra protected contact verification. Those differences change the cost
and quality of any otherwise similar pruning rule. Pandamizu's helper
searches and style logic remain outside the Stage 4B scope.
[Search source](https://github.com/philyawj/Pandamizu/blob/1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe/src/search.cpp) ·
[Position source](https://github.com/philyawj/Pandamizu/blob/1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe/src/position.cpp)

**Pandatran.** The local main source is
`9e7c4e9`. The checkpoint progression adds fail-soft search, draw-safe
transpositions, guarded reductions, a tapered evaluator, clock and
sliding changes, bounded quiet history and staged quiescence. The
Fortran source keeps material and repetition gates in the selective
node predicate. Quiet order learns both the cutoff and preceding
unsuccessful quiets. The phase score distinguishes pawn structure,
pawn-safe reach and enemy-heavy-piece-scaled king shelter. Staged
quiescence avoids full legal lists when stand-pat or capture-only work
suffices. Later SEE pruning saved fixed-depth work but failed an
independent match gate at 52.0% over 64 pairs. An early-exit stalemate
probe saved 10.3%–13.1% on fixed work and scored 56.6% on 128 games
against checkpoint 10. The separately reserved v1.0 match scored
77.0% at 5+0.05 and 85.0% at 10+0.1. Differences in evaluation and
search depth are plausible contributors. Neither match isolates a feature.
[Search](https://github.com/philyawj/Pandatran/blob/9e7c4e9/src/chess_search.f90) ·
[Evaluation](https://github.com/philyawj/Pandatran/blob/9e7c4e9/src/chess_evaluation.f90) ·
[Experiments](https://github.com/philyawj/Pandatran/blob/9e7c4e9/EXPERIMENTS.MD) ·
[Confirmation](https://github.com/philyawj/Pandatran/blob/9e7c4e976be2e3f3ba96eb03fcf416cc13f181b1/benchmarks/CONFIRMATION.md)

**Additional implementations.** Stockfish 17.1 search links reduction
size to move count, history and node type, then verifies improvements.
Its null probe combines depth and static margin, while reverse futility
has different guards and activation. Those parameters depend on its
evaluation, frame metadata and cut-node prediction. Historical Ethereal
12.75 shares attack geometry across mobility, passed-pawn safety,
threats and king pressure, and separates pawn/king caching from full
position evaluation. Its file, opposition and conversion features show
that handcrafted evaluation need not equate progress with an advancing
rank. Donna demonstrates root PVS and history-conditioned LMR in Go
with stored per-ply state. Its global search state is a poor fit for
Pandafish's single-session ownership contract. GPL source is consulted
for algorithmic design only. Stage 4B implementations use independent
Go logic and weights.
[Stockfish search](https://github.com/official-stockfish/Stockfish/blob/sf_17.1/src/search.cpp) ·
[Ethereal classical evaluator](https://github.com/AndyGrant/Ethereal/blob/v12.75/src/evaluate.c) ·
[Donna root search](https://github.com/michaeldv/donna/blob/master/search.go)

## Pandafish bottlenecks and prior evidence

| Mechanism | Diagnosed limitation and possible cause | Next evidence |
| --- | --- | --- |
| Ordering and late work | Coordinate generation order places many viable quiets arbitrarily. Prior positive and signed history missed exact-work cost targets, a weak surrogate for depth at equal clock. Earlier quiet-count LMR gained 57% direct but regressed the small Skill 3 screen. Quiet ordering and reduction interacted in both predecessor engines. | Compare a history/LMR package with the matched fixed-depth workload and strict clocks. If it barely activates, distinguish a small depth-five opportunity from expensive ordering. |
| Position evaluation | Static coordinate terms cannot distinguish same-square blocked and active pieces, castled and exposed kings with identical coordinates, or blocked and clear corridors. Stage 4's 52.34% and 50.78% screens were too small to resolve modest effects. Stronger comparator engines price related terms together. | Test tapered contextual evaluation as a package on the entry search. Use matched geometry, phase and mirrored controls, then distinguish gains from fewer nodes per second. |
| Cache and tree width | TT score reuse requires exact depth and the occurrence fingerprint, which is necessary for safe history-sensitive identity. It conservatively discards reusable deeper non-PV bounds. Direct mapping can let unrelated deep positions block stores at colliding indices. Root later moves start with full-width child windows. | Look for deeper qualified hits and root scout savings. Scope any deeper-bound approximation to narrow non-mate windows and retain the full history identity. |
| Null and futility | The older verified null search paid almost all its nominal node savings in extra work, and a full-opponent-ply variant cut only about 5% of nodes. Pandamizu's verified implementation cut ordinary deep scouts on a selective, positional parent. Its failed reverse futility illustrates that more reported depth can still lose playing strength. | Measure guard activation, hash/update cost, and quiet mate refutations on the stronger candidate. Keep artificial history and TT results isolated. |
| Tactical horizon | The main CPU hotspot is legal generation and ordinary attack classification. Quiescence can see captures and evasions but generally misses quiet checks, with specific contact defense. Historical broad quiet checks selected helpful positions but lost the screen or missed cost/relevance gates. | Analyze freshly played losses under a pinned reference. Pursue a smaller geometry- or SEE-gated mechanism only if the position and time evidence identify a recurring horizon problem. |
| Endgame conversion | Equal material does not imply equal drawing chances. The rank-only king term has no concept of supported passers, distant blockades or the opponent's restricted escape squares. Existing terminal and repetition behavior fixes rules rather than conversion. | Probe guarded conversion and pawn races separately from legality. Favor cheap context whose activation can be quantified, and avoid speculative draw scores. |
| Go state and time | Warm TT ownership and per-ply child cells already prevent much repeated allocation. Cold TT bytes dominate the measured heap profile. Move generation and copying remain expensive, while Stage 3's repetition unwind change saved only 2.09%. Fixed time allocates nearly the same fraction across stable and unstable roots. | Compare completed depth, node rate and incomplete-iteration tails before changing state or budgets. Preserve actual clock reserves and the Stage 2 controller. |

Fixed-depth results diagnose changes in the effective branching factor.
At depth five, the entry batch visits 43,544,460 nodes and H1 visits
40,752,500 across the same 1,145 roots. The aggregate geometric
depth-five node ratio implies approximately 1.3% lower effective branching
factor in this mixed workload. This approximation includes iterative
passes and quiescence. The 26 changed choices and 1.7% elapsed saving
show why tree size alone does not resolve practical strength.
[Entry workload](entry-warm.txt) · [H1 workload](h1-warm.txt)

### Played losses

The first checkmate loss of each color in each H1 shard supplies two
earlier probe positions, near one and two thirds of the actual played
line. The sampler preserves the complete UCI history. On these eight
roots, H1 reproduced all eight played choices and the entry reproduced
seven under a separate 100 ms request. Stockfish 19 at 100,000 nodes
preferred H1's move outright on seven. In the only actor disagreement,
H1 repeated 18.Bd5 and matched the reference, while the entry chose
18.c3 with 37 cp of thresholded loss. H1 reached one further iteration
on two positions. The media workload was active during these replay
probes, so their equal-time depth and response durations are descriptive.

The lost second-shard Black game was already +370 cp for Black at ply
43 and only +14 cp at ply 87 by the independent reference. Both sampled
moves matched Stockfish. The samples locate a promising interval for
conversion diagnosis without attributing the loss to either observed
decision. In the first-shard rook ending at ply 119, both engines and
Stockfish preferred ...Kc6, yet the independent relative score was
−289 cp versus −91 cp from H1. This supports inspecting pawn/rook
conversion and search horizon separately from basic move legality.
[Sampler](loss_controls.go) · [Played histories](h1-loss-controls.json) ·
[Independent references](h1-loss-reference/references.jsonl)

The pinned Pandatran checkpoint 10 and Pandamizu v1.0 binaries matched
seven and six of H1's eight choices respectively. Both chose 75.Ra2
instead of 75.Kb4 in the
already lost queen-versus-rook position. Pandamizu chose 18.c3 where
the 100,000-node Stockfish and H1 choices were 18.Bd5. These no-book
position probes display some cross-engine disagreements without
establishing a transfer score. The eight-position selector deliberately
samples observed defeats, so it cannot estimate a general error rate.
[Binary pins](transfer-identities.txt) · [Probe records](transfer-loss-probes)

### Follow-up work and host hold

All 18 cold controls completed at depths five and six. H3's root scout
alone cut 22.44% and 22.56% of nodes respectively, with identical
choices and scores at depth six. The cold fixture uses a zero-value
worker, so it disables H3's deeper TT policy and H1/H4's selective
session features. In the 1,145-root warm production-path workload,
H3's combined package cut 4.59% of nodes versus entry. H4 and H1
visited identical warm trees at depth five. The H4 null threshold
requires deeper narrow nodes than H1 typically encounters at that
horizon. The production depth probes found near-zero savings at six
plies and 22.14% fewer nodes at seven. The H4 clock changes prospectively
to 10+0.1 to exercise that activation regime.
[Cold signatures](cold) · [H3 warm receipt](h3-hold-warm.txt) ·
[H4 warm receipt](h4-hold-warm.txt)

Two H2 cost attempts captured media/indexing activity at their start.
Their complete fixed-depth signatures match each other at 44,868,763
nodes. Their apparent throughput ratios versus the earlier clean
entry sample were 0.781 and 0.787. These values describe the recorded
runs and have no controlled throughput weight. H6 reproduces all H2
moves, scores and nodes in the 1,145-root sample. Its first timing
comparison also ran during the host hold, so its 0.955 elapsed ratio
has no promotion weight.
[First H2 attempt](h2-warm.txt) · [Resumed H2 attempt](h2-warm-resume-contended.txt) ·
[H6 exact-work report](h6-warm-parity.json)

H1's games ended with 50 checkmates, nine repetitions, two fifty-move
draws and three insufficient-material draws. The median clock
remaining at the last recorded turn, pooled over both clocks, was
1.056 seconds. That observation and the previously negative v0.22
clock screen offer weaker evidence for increasing the time budget than
for improving move quality and search width. Preserve the clock
policy while isolating the current candidates.
[H1 game records](h1-screen) ·
[Historical clock decision](../../../../docs/RESEARCH_V022.md)

### Agenda after the first three screens

1. Integrate H2's stronger leaf score with H1's cheaper late-quiet
   search. The separate advancing screens justify the interaction
   test. The expected gain is a hypothesis for fresh longer-clock games.
2. Resolve H4 at a clock that reaches its observed activation depth.
   The depth-seven effect and shallow near-equivalence explain why
   repeating an old shallow Stage 3-style surrogate could miss it.
3. Keep the original H2 kernel after H6's exact-work miss. A different
   future optimization such as caching occupancy-independent pawn
   features would target the cost added by H2 more directly than
   another traversal-only adjustment.
4. Preserve H3 for a rooted scout-only ablation on the stronger search
   context. The combined package's confidence interval and small warm
   benefit give it lower priority than the two advancing components.
5. Defer further check extensions, adaptive time and larger state
   modernization. The historical compact search experiment cut exact
   work but scored 46% direct. A future incremental state change needs
   measured warm legality or evaluation cost, explicit castle, capture
   and promotion transitions, and the same move/score/node proofs.
   None of these directions requires replacing the rules backend.

## Experimental interpretation

The five pair bins preserve the color correlation of each opening. At
32 pairs and pair SD 0.28, the approximate two-sided 95% half-width is
9.7 percentage points. At 128 pairs it is about 4.9 points. A borderline
result on a small screen can support a separately allocated follow-up,
but its descriptive interval does not qualify the engine. The project
uses its frozen exact pair-percentile calculation and a fixed-sequence
confirmation design. Fishtest's generalized sequential boundaries would
require implementing and validating a new analysis before play.
[Fishtest mathematics](https://official-stockfish.github.io/docs/fishtest-wiki/Fishtest-Mathematics.html) ·
[Stage 4B protocol](PLAN.md)
