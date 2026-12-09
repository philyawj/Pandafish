# H2 · pawn-safe minor-piece mobility

Preregistered after H1 screened out and the playing baseline was restored.
H2 uses the same frozen parent as H1. The candidate tests current
position-dependent access for knights and bishops, with no H1 term.
Development of a bishop behind a friendly pawn wall and development of a
bishop with an open diagonal can get the same marginal piece-square score.
The archived 33.Ne1 case from game `u4xtX1iv` motivates inspecting quiet
piece activity. Its subsequent tactical deterioration cannot establish
static-evaluation causation. The v0.23 phase-map failure had no actual
occupancy or pawn-control input. The v0.16 exposure failure penalized
pieces on attacked/undefended squares and left its motivating quiet leaves
unexplained. H2 counts destinations and limits the additional attack work
to minors. Pandamizu's all-piece mobility result justifies a screen after
local feasibility, with cost and search effects measured separately.

For each color, count each knight's and bishop's geometric reach minus
friendly occupancy and squares attacked by opposing pawns. Slider rays
stop at the first blocker. Count opponent-occupied destinations that
survive the same filter. No king/legal pin adjustment, and no response to
castling, EP target or side-to-move metadata. Pins, safe-looking squares
defended by other pieces, backward retreats and favorable sacrifices
are adverse cases. Legal moves and tactical evaluations are still
governed by search. Knight destinations are worth 3 cp at phase 24 and
2 cp at phase 0. Bishop destinations are worth 3 cp in both phases.
Blend the signed difference using the existing 24-point phase. No
cache, mobility tuning, extra terms, or move-generation change. Reuse
the backend's occupied attack geometry via a value-returning mask.

Before play require independent scalar geometry/parity across both colors
and mirrored ranks, phase endpoints, no-minor neutrality, edge-file
and own-blocker controls, pinned/tactical checks and no new evaluator
allocations. Measure activation on all 1,145 historical roots, with at
least 15% nonzero and a matched case showing improved positional
discrimination. Use the same three alternating warm depth-five batches
and <=15% median throughput loss boundary as H1. Inspect actual choices
with the pinned 100,000-node Stockfish diagnostic. Include a historical
quiet-decision root and endgame and tactical controls. Diagnostic choice
loss characterizes tradeoffs. Near-equivalence or adverse examples with
sound correctness do not rule out a practical gain; equal-time strength
controls promotion.

Screen Stage 4 rows 33–64 in allocation-file order, 32 pairs and 64 games
at 5+0.05, two qualified slots, seed base 20261208042. Require >=53%,
independent replay of all games and sound clock, fault, RSS and budget
evidence. On advancement, consume the separate Stage 4 128-pair opening
file once, 256 games at 10+0.1, same two slots, seed base 20261208049.
Require >=55% and paired two-sided 95% lower bound >50% with complete
replay, correctness and reliability. No interim, extension, pooling
or coefficient retry. Allocate up to 0.7 host-hours / 1.4 CPU-hours and
80 actual starts for the screen, up to 3 host-hours / 6 CPU-hours and
288 actual starts for confirmation, plus conservative replay and
fixture-start charges under the stage cap. Performance and diagnostics
use at most 0.25 host-hours / 0.5 CPU-hours.
