# Engine improvement research workflow

The v1.0 release ended the previous research program. The
[v2 charter](../PANDAFISH_V2_ROADMAP.md) sets the staged path forward. The
[checkpoint](RESEARCH_CHECKPOINT.md) records current authorization, starting
identities and next actions. A stage starts after explicit authorization and
acceptance of the preceding gate. A request to find an improvement inherits the
approved scope, baseline, compute limits and match protocol. Live evidence
can suggest hypotheses, and live play requires its own authorization.

1. Begin from the frozen accepted baseline. Reassess recent results and failed
   work. Select one mechanism with a concrete opportunity, correctness
   boundary, candidate cost, sample and decision rule. Record what changed
   if revisiting an old idea. Separate development witnesses from untouched
   confirmation and final families.
2. Exercise targeted correctness and opportunity tests first. Diagnose actual
   timed choices and reference disagreements when relevant. Accept valid
   alternatives of comparable quality. Use cheap exact-work and equal-clock
   controls suited to the hypothesis. Treat prior teacher-loss and cost
   thresholds as historical gates. Adopt a surrogate for v2 only when the
   preregistration explains its decision value.
3. Use the [Go tooling map](RESEARCH_TOOLING.md) for deterministic execution,
   polling, comparisons, calculations and evidence handling. Keep one canonical
   event/observation record and compact summaries under the
   [storage policy](EVIDENCE_STORAGE.md). Save negative, adverse and
   inconclusive results and immutable candidate source/hash. Restore
   the accepted playing baseline before trying a new mechanism.
4. Apply the [v2 match protocol](../tools/benchmark/README.md#v2-qualification-protocol)
   once Stage 2 qualifies it. Run a bounded primary screen and independent
   confirmation only if the declared screen advances. Retain all failures.
   The three-opponent concurrent 50-game suite and its direct practical gate
   belong to the historical fixed-per-move lane. Apply them when explicitly
   reproducing that lane, with unchanged labels and original decisions.
   The v0.22 surrogate exception was a pre-game research decision and its
   original failed gate remains false.
5. Follow the stage budget and stop conditions. Preserve matched-work quality
   and scope an exact-work gate independently from strength. Save progress
   before an interruption and resume only the same protocol on the remaining
   budget. Never use confirmed/held-out data to select the candidate.
6. Keep the compact handoff current. Present the proposed promotion or retained
   baseline, supporting evidence, failed alternatives and limitations in the
   authorized stage PR. If publication is outside scope, stop with the local
   recommendation. The earlier stop-before-commit rule still applies when
   commit/push/PR are outside authorization. The owner reviews and merges, and
   a new stage needs fresh authorization.

## Per-trial record

During Stage 4B, the [stage protocol](../tools/research/validation/v2-stage-4b/PLAN.md)
defines exploration, advancement, independent qualification and stopping.
Coherent packages can be the unit of a hypothesis. A frozen exploratory
stack can provide a development parent, while the accepted playing baseline
changes only after independent qualification. Prior stage gates remain in
their historical records. Stage 5 and Stage 6 retain their own procedures.

Record stage/ID, hypothesis/rationale, parent and candidate source and binary
identities, preregistered gates and commands, oracle and opening identifiers,
settings, host and budgets before work. Append actual checks, complete pairs and
W/D/L, score/interval, CPU/wall/starts, timing/RSS, faults, excluded attempts,
artifact hashes/locations, decision (accepted, rejected, inconclusive or
interrupted), open issues and next action. Retain resolved exclusions and the
remaining budget in the checkpoint. Do not reset budgets or repeat a
completed measurement after a session interruption.
