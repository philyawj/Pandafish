# Pandafish v2.0 stage prompts

Each entry records the owner's exact starting prompt for the indicated stage.
Stage authorization applies to that stage and its stated scope.

## Stage 1 — Research, Repository Audit and Documentation Modernization

Begin Stage 1 of the Pandafish v2.0 development project.

This is a fresh Codex context using GPT-6.2-Sol at High reasoning effort.

Read PANDAFISH_V2_ROADMAP.md in its entirety, along with the existing AGENTS.md and relevant repository documentation. Treat the roadmap as the proposed project charter and Stage 1 as the exclusive scope of this session.

I explicitly authorize research, repository auditing, documentation modernization, roadmap refinement, documentation commits and opening the Stage 1 pull request. I do not authorize engine development or subsequent stages.

# Stage 1 — Research, Repository Audit and Documentation Modernization

## 1. Project objective

Pandafish v2.0 should evolve the existing Pandafish engine into a demonstrably stronger, correct, efficient, portable and reproducible chess engine while preserving its entirely Go-native identity.

The primary competitive objective is to convincingly outperform Pandafish v1.0 under independently qualified, fair conditions.

Pandatran and Pandamizu are independent benchmark opponents and desirable optional strength milestones, not mandatory release requirements.

Do not approach this project as a rewrite or direct port of Pandamizu.

## 2. Existing Pandafish audit

Conduct a comprehensive, evidence-based audit of the actual Pandafish checkout, including:

- Engine architecture and search.
- Evaluation and positional understanding.
- Chess rules and position representation.
- Local Go chess-library backend.
- Transposition tables and search-state management.
- UCI implementation and time management.
- Existing pondering behavior.
- Go-specific performance and memory considerations.
- Correctness and regression testing.
- Custom Go tournament runner.
- Research and benchmarking tools.
- Statistical methodology.
- Historical successful and unsuccessful experiments.
- Agent instructions and development workflows.
- Build, portability and release procedures.

Start with the existing compact research checkpoint and tooling documentation. Follow relevant source and historical evidence references rather than indiscriminately reading every raw artifact.

Distinguish verified capabilities from documented claims, hypotheses and unresolved questions.

Identify which techniques are already implemented, which have previously failed, and which genuinely represent promising new development opportunities.

Do not unnecessarily replace the existing architecture or duplicate existing tooling.

## 3. Learn from Pandamizu and Pandatran

Review the relevant research, successful improvements, unsuccessful experiments, benchmarking methodology, qualification practices and handoffs from Pandamizu:

https://github.com/philyawj/Pandamizu

Also review relevant Pandatran research and benchmark evidence where useful:

https://github.com/philyawj/Pandatran

Prefer available local checkouts where appropriate. Record exact source revisions and references.

Pay particular attention to Pandamizu's successfully promoted search and evaluation improvements, exact-work performance optimizations, failed experiments, experimental stopping conditions, independent confirmation methodology, UCI qualification and final release procedures.

Distinguish confirmed strength gains from inconclusive results and exact-equivalent efficiency improvements.

Determine which lessons are applicable to Pandafish independently, taking into account its existing architecture and the advantages and characteristics of Go.

Conduct additional focused research into Go-native chess-engine development, performance optimization and engine-testing methodology where it provides meaningful value.

Avoid repeating broad chess-engine research that Pandamizu has already completed unless a Go-specific or Pandafish-specific question warrants further investigation.

Rank potential improvements by expected practical benefit, correctness risk, implementation cost, computational validation cost and compatibility with Pandafish's architecture.

## 4. Preserve the Go-native ecosystem

Pandafish must remain entirely Go, including its engine, first-party executable tooling, tests, tournament infrastructure and research programs.

Preserve the existing strict repository language requirements.

No Python, shell or other non-Go first-party source files, disguised source files or embedded script fixtures are authorized.

Production builds must remain pure Go with CGO disabled.

Existing supported Go race instrumentation and optional independent external validation executables remain permitted for development purposes.

Preserve and improve the existing custom Go tournament runner rather than replacing it with fastchess, Cute Chess or another external tournament framework.

Audit the runner against relevant external testing methodology. Identify improvements needed for fair scheduling, reproducible paired openings, clock accuracy, process management, interruption recovery, independent legality validation, statistics and evidence handling.

Recognize that the engine and runner currently share chess-library infrastructure. Their agreement alone is not independent correctness evidence.

Prefer extending existing Go research tools over introducing duplicate orchestration systems.

Reserve Codex reasoning for hypothesis selection, implementation, diagnosis and interpretation. Delegate deterministic execution, calculations, measurement aggregation and routine evidence processing to Go tools.

No implementation is authorized during Stage 1.

## 5. Modernize the agent instructions and documentation

Modernize AGENTS.md and the supporting Markdown documentation for Pandafish v2.0.

Preserve valuable historical knowledge, failed experiments, project-specific instructions, release conventions, source constraints, autonomous experimentation capabilities and evidence-storage policies.

Prefer updating and consolidating existing documentation rather than creating a parallel collection of redundant v2 documents.

Explicitly reconcile the existing development pause, historical three-opponent screening requirements, prior experimental gates and previous stop-before-commit instructions with the newly authorized stage-based development workflow.

Do not leave contradictory active instructions for future Codex sessions.

Do not retroactively change historical experiment outcomes or reinterpret previously failed gates as passed.

Respect the existing historical documentation mapping, transition records and evidence-inventory mechanisms. Create required non-executable provenance records when modifying historically mapped documents.

Keep AGENTS.md concise and practical. Place detailed research procedures and stage-specific instructions in the appropriate linked documents.

Preserve the existing factual engineering prose and PR/release writing conventions.

Do not delete, migrate or rewrite historical raw evidence.

## 6. Refine the v2.0 roadmap

Refine PANDAFISH_V2_ROADMAP.md based on the audit.

Establish actionable, repository-specific:

- Development priorities.
- Implementation sequencing.
- Stage-specific scope and deliverables.
- Frozen baseline requirements.
- Correctness prerequisites.
- Benchmark profiles and resource fairness.
- Screen and confirmation protocols.
- Statistical promotion criteria.
- Independent opening-family allocation.
- Held-out final qualification.
- Computational budgets.
- Experimental stopping conditions.
- Hardware and deployment requirements.
- Release gates.

Preserve the proposed six-stage structure unless a meaningful architectural reason supports an amendment.

The existing proposed computational ceilings are 58 aggregate local CPU-hours, 30 benchmark host wall-hours and 5,712 game starts across Stages 2–6.

Treat these as proposed maximums, not required expenditure.

Evaluate their feasibility and recommend justified adjustments where appropriate. Do not silently increase budgets or weaken qualification criteria.

Protect final qualification resources from earlier development work.

Prefer a simple, validated statistical decision procedure over unnecessary statistical infrastructure. Specify the proposed hypotheses, sample sizes or caps, independent confirmation requirements, uncertainty reporting and decision thresholds.

Do not repeat all historical three-opponent screens by default if a more efficient evidence-based protocol is justified.

Stage 2 should establish the necessary correctness and measurement foundations before competitive development begins.

## 7. Mandatory real UCI pondering

Pandafish v2.0 must support genuine UCI pondering, disabled by default.

Audit the current implementation, including its documented restart behavior upon ponderhit.

Review Pandamizu's pondering architecture and qualification methodology for applicable lessons.

Develop a Go-native implementation and validation plan covering:

- Actual search during the opponent's turn.
- Preservation of useful search work upon ponderhit.
- Correct clock accounting.
- Ponder misses and cancellation.
- Legal predicted opponent replies.
- Responsive stop and quit handling.
- No premature or duplicate bestmove output.
- Position and search-state ownership.
- Goroutine lifecycle and synchronization.
- Race safety.
- Low-clock behavior.
- Ordinary non-ponder regression tests.
- Credential-free lichess-bot integration.

Pondering does not require parallel search.

Determine the most appropriate implementation stage from the existing architecture.

Prefer establishing the necessary search-controller lifecycle foundation earlier if substantial changes are needed. Stage 5 remains the latest planned implementation point.

Keep controlled primary strength benchmarks ponder-disabled and independently qualify the feature.

Do not implement pondering during Stage 1.

Do not automatically add Chess960, NNUE, parallel search, personality development or other new capabilities simply because Pandamizu supports or investigated them. Recommend additional scope only when evidence justifies it and preserve existing supported behavior.

## 8. Persistent context and operating model

The intended development workflow uses GPT-6.2-Sol High throughout, with a fresh Codex context for every stage.

Each stage must have:

- Explicit owner authorization.
- A dedicated development branch.
- A defined starting baseline.
- A bounded scope and computational budget.
- Appropriate evidence and qualification requirements.
- A durable handoff.
- One focused pull request.
- An owner-controlled review and merge gate.

Persist all relevant findings, decisions, experiment results and instructions in the repository so future sessions do not depend on previous conversational context.

Record this exact Stage 1 starting prompt in PROMPTS.md or an appropriate existing equivalent.

Establish a compact, durable handoff structure that allows future sessions to resume without rereading the entire research history.

Preserve interruption and recovery procedures. Future context or usage interruptions must not reset experiment budgets or cause completed measurements to be unnecessarily repeated.

Operate autonomously within the approved Stage 1 scope.

## 9. Stage 1 boundaries

This is a research, auditing, planning and documentation-only session.

Do not:

- Modify engine source.
- Modify tournament runner or research-tool source.
- Change dependencies.
- Implement search or evaluation improvements.
- Implement pondering.
- Launch engine matches.
- Run lengthy performance campaigns.
- Produce speculative implementation prototypes.
- Build release packages.
- Start live Lichess games.
- Access or modify production Raspberry Pi systems.
- Change bot configurations.
- Publish a release.

Lightweight source inspection, existing documentation tooling and routine verification are permitted where necessary.

Be thorough but resource-conscious. Avoid unnecessary research duplication, excessive documentation, speculative complexity and unbounded work.

## 10. Deliverables and review gate

Create a dedicated development/v2-stage-1 branch from the appropriate current main baseline.

Complete:

- An evidence-based repository and architecture audit.
- A prioritized assessment of transferable Pandamizu and Pandatran learnings.
- Modernized AGENTS.md and supporting documentation.
- A refined PANDAFISH_V2_ROADMAP.md.
- Concrete experimental and qualification protocols.
- A justified recommendation for pondering implementation sequencing.
- A prioritized Stage 2 scope.
- A durable Stage 2 handoff.
- Required historical documentation provenance records.

Commit the documentation changes and open a focused pull request against main.

Provide a concise completion report covering:

1. The current Pandafish architecture and existing capabilities.
2. The highest-value competitive improvement opportunities.
3. Which Pandamizu techniques are already implemented, transferable, unsuitable or previously unsuccessful.
4. The existing Go tournament runner's strengths and necessary improvements.
5. Recommended pondering implementation stage and rationale.
6. Updated documentation and agent workflow.
7. Recommended statistical promotion and final qualification criteria.
8. Computational budget feasibility and any proposed adjustments.
9. Remaining uncertainties, limitations and blockers.
10. Exact Stage 2 readiness and recommended implementation priorities.

State which findings are verified and which require future measurement.

Verify that the PR contains only authorized documentation and associated non-executable provenance changes.

Do not merge the pull request.

Do not begin Stage 2.

Stop at the Stage 1 owner review gate.
