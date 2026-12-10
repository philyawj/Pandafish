# Pandafish v2.0 development roadmap

Stage 1 proposal for owner review. The primary release claim is a clear,
independently qualified gain against frozen Pandafish v1.0. Pandatran and
Pandamizu are optional strength benchmarks. Pandafish evolves its existing
engine, rules backend and native tournament runner. Default-disabled genuine
UCI pondering is a separate required release gate.

Start with the [compact handoff](docs/RESEARCH_CHECKPOINT.md),
[repository audit and ranked opportunities](docs/REPOSITORY_AUDIT_V2.md),
[benchmark protocol](tools/benchmark/README.md#v2-qualification-protocol)
and [pondering plan](docs/ENGINE.md#v2-pondering-plan).

## Scope and operating model

- Keep all first-party program, test and research source in Go, including
  fixtures and helpers. Build with CGO disabled. Data, Markdown, configuration
  and short command invocations are allowed. Native Go race instrumentation
  and pinned external executables may be used for development validation.
  Release runtime requires no network, GPU or downloads.
- Preserve standard-chess UCI behavior and the six existing macOS/Linux/Windows
  amd64/arm64 targets. Develop and qualify natively on Apple Silicon M2.
  Linux ARM64 Raspberry Pi is the deployment target. Cross-builds establish
  build coverage. Native Pi, bot configuration, live games and deployment
  need separate owner authorization. Chess960, parallel search, NNUE and
  personality work require an explicit scope decision.
- Use GPT-6.2-Sol High in a fresh context for each stage. Verify current
  merged main and the last accepted handoff. Require explicit owner approval
  for the stage, budget, publication and any expansion of scope. Start a
  dedicated `development/v2-stage-N` branch. Record the exact authorized
  starting prompt in [PROMPTS.md](PROMPTS.md), the starting commit, frozen
  baseline and ledger. Work autonomously within that authorization.
- Preserve rejected trials, adverse cases and original gates. Separate
  correctness, exact-work efficiency, strength and integration decisions.
  Open one focused PR when authorized, including check status and remaining
  risks. Owner review and merge end each stage. A numbered substage needs
  approval and inherits remaining budget. Release publication is a separate
  gate. Preserve [documentation provenance](RELEASING.md#prepare-and-review)
  and the [evidence policy](docs/EVIDENCE_STORAGE.md).
- Save progress at safe boundaries using the
  [research workflow](docs/RESEARCH_WORKFLOW.md) and
  [Go tooling map](docs/RESEARCH_TOOLING.md). Recovery uses the original
  manifest, completed pairs and charged starts. Context, usage or host
  interruptions never reset the ledger. Keep the compact handoff current with
  artifact identities, accepted and rejected work, checks, budgets and the
  first next action.

## Resource ceilings and stop rules

All figures are proposed ceilings for owner review. Stage 1 retains the
original limits and allocates the final reserve explicitly.

| Stage | Aggregate CPU-hours | Benchmark host wall-hours | Game starts |
| --- | ---: | ---: | ---: |
| 1 · audit | Routine checks | Routine checks | 0 |
| 2 · foundations | 6 | 4 | 512 |
| 3 · search and performance | 12 | 6 | 1,200 |
| 4 · evaluation | 12 | 6 | 1,200 |
| 5 · integration and pondering | 16 | 8 | 1,600 |
| 6 · release qualification | 12 | 6 | 1,200 |
| Stages 2–6 total | 58 | 30 | 5,712 |

Charge CPU time of runner, engines and relevant children, including substantial
profiles, fuzz/perft and benchmarks. Count occupied benchmark wall time once per
host during overlap and sum across hosts. Record verified suspension separately.
Charge every game start, including integration, replay, aborted and replacement
games. Estimate conservatively when accounting is incomplete. Reserve capacity
to complete both colors before dispatch and use a bounded job watchdog.
Routine builds and tests are separate from game jobs. No external paid compute.

Protect all Stage 6 resources. Reserve up to 4.5 host-hours, 9 CPU-hours and
960 charged starts for the primary 384-game campaign and recovery.
This covers 384 launches, 384 independent replays, 96 replacement
launches and up to 96 associated replay attempts. Protect the remaining
1.5 host-hours, 3 CPU-hours and 240 charged starts for required runtime
checks. Keep optional transfer games off the critical path and use only
measured surplus after required checks. Within Stage 5, reserve at least
2 host-hours, 3 CPU-hours and 64 starts for pondering and clock validation
before optional work.

Pandamizu's historical 10+0.1 confirmations took roughly 32–33 seconds per
game at one effective slot on M2. At that rate the 384-game final requires
about 3.4–3.5 slot-hours plus overhead and recovery. A single slot needs a
conservative forecast under 42 seconds/game including overhead to fit 4.5
hours without retries. Stage 2 must measure throughput, tail duration and
fault rates and forecast below that ceiling with recovery headroom
(target 3.75 occupied hours for the fully scheduled sample). If one slot
cannot fit, qualify two using development-only identity and clock checks.
5,712 starts in 30 hours would require about 190 starts/hour across all
stages. The caps do not imply that throughput or a statistically decisive
result. Prefer fewer development confirmations and retain the 192-pair
primary. If qualified capacity still falls short, present measured options
for owner approval before competitive work, without using the holdout or
weakening the gate.

Stop ranked strength experiments when planned objectives finish, three
consecutive preregistered hypotheses fail their advancement or promotion
criteria, a material correctness defect or invalid benchmark remains unresolved,
or the next run will not fit its budget. A strength promotion resets the miss
count. Infrastructure repair, exact-work wins and retuning a failed mechanism
do not reset it. Stop early for a concrete loss of diagnostic value and preserve
the evidence. An inconclusive result retains the baseline. Finish required
scoped checks and the handoff within the remaining budget.

### Stage 4B reallocation

Stage 3 charged 0.210 CPU-hours, 0.100 occupied host-hours and 120 starts.
Stage 4 charged 0.571 CPU-hours, 0.339 occupied host-hours and 400 starts.
Their combined 24 CPU-hours, 12 host-hours and 2,400 starts therefore had
23.219 CPU-hours, 11.561 host-hours and 1,880 starts unspent. Stage 4B draws
20 CPU-hours, 10 host-hours and 1,800 charged starts from that balance.
The residual 3.219 CPU-hours, 1.561 host-hours and 80 starts remain
unassigned. The project ceilings remain 58 CPU-hours, 30 host-hours and
5,712 starts. The Stage 5 and Stage 6 allocations are unchanged.
[Stage 3 ledger](tools/research/validation/v2-stage-3/resume-01/ledger.json) ·
[Stage 4 ledger](tools/research/validation/v2-stage-4/ledger.json)

## Six stages

### 1. Research, repository audit and documentation modernization

Audit the v1.0 checkout and relevant independent engine evidence. Deliver the
refined charter, concrete protocols, agent documentation, compact handoff,
exact prompt and corresponding provenance. Verify a documentation-only PR.
No engine, dependency or tool changes, matches, lengthy jobs, packaging, live
operations or later-stage activity. The owner reviews the PR before any
implementation starts.

### 2. Correctness, Go tournament runner and frozen baseline

1. Freeze v1.0 and a tag-native rebuild recipe. Compare fixed-depth signatures,
   UCI identity, build settings, dependency bytes and hashes. Preserve the
   original artifact and source even if an independently justified correction
   becomes the next accepted baseline.
2. Qualify legality, perft, repetition/hash and end states against independent
   vectors and replay. Reproduce suspected rule or timing defects before
   fixing them. Keep fixes narrow and document changes to playing behavior.
   Add regression tests for warm cache/history and engine/session ownership.
3. Harden the Go runner's protocol, clocks, schedule, start ledger, pair
   recovery and reporting, in that order of dependency. Keep legacy
   fixed-movetime readers and flows working. Validate fail-closed behavior
   and the statistical method using Go fixtures before using match outcomes.
4. Isolate per-search lifecycle and time ownership so v2 can later change a
   worker's clock during pondering. Pin ordinary and legacy UCI behavior
   with deterministic transcript and fixed-depth parity tests. Defer the hit
   transition, Ponder option and reply prediction to Stage 5.
5. Pin licensed opening families, reserve the sealed Stage 6 schedule and
   run bounded development-only identity pilots. Publish the actual resource
   profile, score-variance range, platform limits and analysis validation.

**Gate.** Both modules pass normal/race/vet checks, pure-Go builds pass,
independent rules and runner audits pass, resume preserves exactly the
planned pairs, and an authorized host/profile can support the frozen final
sample with recovery margin. Freeze the accepted Stage 2 playing baseline,
tools, opening commitments and runbook. A material defect or unqualified
campaign capacity blocks competitive development.

### 3. Search and Go-native performance

Profile the accepted engine using current fixed-depth and timed workloads.
Prefer a measured low-cost quiet cutoff history mechanism or guarded LMR only
with a changed rationale covering the failed Pandafish predecessors. Treat
exact-work optimizations as a distinct lane. Run at most three ranked
hypotheses and plan one full confirmation by default. Reserve an independent
integrated check before attempting multiple promotions.

**Gate.** All retained changes pass their predeclared criteria, parity or
correctness boundaries and relevant UCI regression tests. Qualify retained
combinations against the stage-entry engine using independent families if
multiple behavior changes are combined. A documented unchanged baseline is a
valid outcome.

The [Stage 3 handoff](docs/STAGE_3.md) records the completed profile, the
H1 performance-gate failure and the accepted Stage 2 playing baseline.

### 4. Evaluation

Start with a single tapered pawn term tied to a diagnosed failure class or a
low-cost pawn-safe mobility term with sufficient activation. Keep each isolated
and measure symmetry, mirrored ranks, phase, endgames, move-state consistency,
cost and tactical adverse cases. Choose a fixed reasonable scale before the
screen. No broad fitting or repeated attempts on one confirmation set. Budget
one full confirmation by default and reserve a stack check if needed.

**Gate.** Retained terms pass invariants and the independent strength rule.
Record runtime and interactions. Freeze the accepted checkpoint.

Stage 4 completed two isolated, independently replayed screens. The front
passed-pawn and pawn-safe minor mobility trials both missed the 53% rule.
The Stage 2 playing baseline remains accepted for owner review.
[Stage 4 handoff](docs/STAGE_4.md)

### 4B. Extended competitive research and development

Research search, evaluation and their interaction on the frozen Stage 4
playing engine. Comparative source inspection, native profiling, engine
diagnostics and paired development play guide a ranked agenda. Predeclare
coherent packages, refinements, ablations and independent samples. A
provisional stack may use exploratory winners while the accepted baseline
continues to require independent qualification.

The three-miss stopping rule and historical Stage 4 screening thresholds
do not apply here. Use fixed fresh samples and the prospective
[Stage 4B protocol](tools/research/validation/v2-stage-4b/PLAN.md). Promotion
still requires at least 55% observed and a paired 95% lower score bound
above 50%, with multiplicity handled where applicable. Prioritize a direct
qualified comparison against original v1.0. Continue while a meaningful
experiment fits the budget and has reasonable expected value. Stop for
material unresolved defects, budget exhaustion, scope exhaustion or
diminishing returns after a substantial qualified gain. Preserve experimental
source and adverse evidence. Submit one PR for owner review before Stage 5.

Stage 4B passed with the H5 playing baseline, which combines history-ordered
quiet reductions and contextual tapered evaluation. It scored 80.47% over
256 games against the Stage 4 engine and 78.39% over 192 games against
original v1.0 on independent 10+0.1 samples. The accepted source and exact
binaries are frozen for owner review. [Stage 4B handoff](docs/STAGE_4B.md)

### 5. Integrated strength and genuine UCI pondering

Finish and independently qualify default-disabled genuine pondering using the
[engine plan](docs/ENGINE.md#v2-pondering-plan). Keep this work isolated from
strength changes. Review integrated search/evaluation evidence, keep at most
the remaining highest-value scoped experiments, and run a prequalification
check vs v1.0 using development-only families. Verify 3+2 and low-clock
safety with pondering on and off and a credential-free client. Measure
idle/shared-host behavior. Freeze an exact release candidate and its defaults.

**Gate.** Required pondering passes its dedicated test matrix and native
ordinary-search behavior is qualified. Prequalification provides credible
grounds to spend the final reserve. Existing unresolved protocol defects,
material regressions or an unpromising integrated candidate stop progression.
[Stage 5 handoff and frozen candidate](docs/STAGE_5.md)

### 6. Release qualification, packaging and review

Once the candidate and protocol are immutable, unseal a single primary
192-family/384-game comparison to v1.0 at the qualified 10+0.1 profile.
Require paired two-sided 95% lower score bound above 50% and an observed
score of at least 55%, subject to the prespecified
[analysis](tools/benchmark/README.md#analysis-and-decisions). Report optional
external comparisons descriptively on separate families. Independently replay
all counted primary games and audit clocks and outcomes. Inconclusive or failed
qualification leaves a blocked release gate. The holdout stays spent.

Run both modules' checks and native UCI, ordinary clock and ponder tests.
Include a 30-minute M2 search/idle soak, resource and stop-latency samples,
defined contention and a bounded 3+2/low-clock lane. Run a Linux ARM64
cross-build and, with authorization, a native Pi runtime smoke with clock,
memory and thermal checks. Explicitly label pending native checks for owner
review. Build the six distribution targets with CGO disabled. Follow the
[release procedure](RELEASING.md) for reproducible checksums, licenses,
installation instructions, version reporting and release evidence. Attribute
match results to the tested binary. A version-only rebuild needs source parity,
fixed-work parity, handshake, client and packaging verification. A playing
change requires a new approved candidate and untouched confirmation allocation.

**Gate.** Held-out strength, correctness, reliability, mandatory pondering and
distribution checks pass. Record actual platform and hosted-check coverage.
The owner controls merge, tagging, release publication and any separate
deployment. An incomplete required gate leaves an RC or blocked review.

The exact RC completed all 192 final pairs, passed independent replay and
passed the strength gate. M2 runtime and clock qualification passed with
the predeclared deployment default and one chess search worker. The
version-only v2.0 rebuild and verified distribution are ready for owner
review. The full final allocation is consumed.
[Stage 6 qualification and limitations](docs/STAGE_6.md)

Future separately authorized research can start with the verified playing
baseline after v2.0 publication, the independent Go tournament and replay tooling, and the
preregistered package and confirmation methods used in Stage 4B. Preserve
search and evaluation efficiency, conversion and practical time management
as separate measurable directions. Prior successful mechanisms and adverse
cases provide development evidence. Use fresh confirmation families and a
new budget when testing any change.
