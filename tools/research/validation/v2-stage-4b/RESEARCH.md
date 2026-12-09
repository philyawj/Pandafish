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
