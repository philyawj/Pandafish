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

## Stage 2 — Correctness, Go Tournament Runner and Frozen Baseline

Starting main commit: `b4cd8fd5fe733df5491446079623c015e08a9f10`.

Begin Stage 2 of the Pandafish v2.0 development project: Correctness, Go Tournament Runner and Frozen Baseline.

This is a fresh Codex context using GPT-6.2-Sol at High reasoning effort.

I explicitly authorize Stage 2 implementation, local testing, bounded computational experiments, documentation updates, commits, pushing the dedicated branch and opening the Stage 2 pull request.

## 1. Establish context and scope

Verify that Stage 1 PR #44 has been merged and that the current main branch contains its approved documentation.

Read AGENTS.md, PANDAFISH_V2_ROADMAP.md, PROMPTS.md, docs/RESEARCH_CHECKPOINT.md, docs/REPOSITORY_AUDIT_V2.md and the relevant linked research, engine, benchmark and release documentation.

Treat the approved roadmap and Stage 2 handoff as authoritative. Do not assume access to previous conversational context.

Create development/v2-stage-2 from the verified merged main baseline. Record the exact starting commit and this prompt in the existing prompt ledger.

Stage 2 is exclusively concerned with establishing trustworthy correctness, measurement, search-lifecycle and experimental infrastructure before competitive strength development begins.

## 2. Preserve Pandafish's identity

Maintain the strict Go-only requirements established in AGENTS.md.

All first-party engine, tooling, testing, benchmarking and research source must remain Go. Production builds must use CGO_ENABLED=0.

Preserve and improve the existing custom Go tournament runner and research infrastructure. Do not replace them with fastchess or another external framework.

Pinned external executables may be used for independent development validation as permitted by the approved roadmap.

Reuse existing Go tooling wherever practical. Delegate deterministic execution, calculations, measurements, statistics and evidence processing to Go. Reserve model reasoning for engineering decisions, diagnosis and interpretation.

Avoid unnecessary rewrites, duplicate infrastructure and speculative complexity.

## 3. Freeze and verify the v1.0 baseline

Follow the approved baseline protocol.

Verify the published Pandafish v1.0 artifact, checksums, release source identity and native M2 rebuild.

Preserve the original v1.0 reference independently of any subsequent corrections.

Establish reproducible build commands and fixed-depth search signatures, including applicable move, score, depth, node and principal-variation evidence.

Verify ordinary UCI behavior and search decisions before making behavior-affecting changes.

Document any differences between the published binary and native rebuild rather than assuming equivalence.

Run applicable tests and validation in both the root Go module and the nested chess module.

## 4. Establish correctness foundations

Follow the Stage 1 audit's prioritized correctness findings.

Validate move legality, perft, repetition, position and hash consistency, draw and terminal-state handling, search cancellation and time management using independent evidence.

The engine and tournament runner share chess-library infrastructure. Agreement between them alone is insufficient independent validation.

Use a pinned independent rules and replay oracle where appropriate.

Reproduce suspected defects before implementing fixes. Keep confirmed corrections narrowly scoped and distinguish them from speculative strength improvements.

Preserve existing supported behavior unless a correction is explicitly justified and tested.

Add focused regression coverage for corrected behavior.

## 5. Improve the existing Go tournament runner

Implement the Stage 2 runner requirements in the dependency order established by the roadmap and research checkpoint.

Prioritize:

- UCI transport reliability and process lifecycle management.
- True increment-based game clocks and precise monotonic time accounting.
- Correct timeout, flag, illegal-move and crash handling.
- Independent legality and outcome replay.
- Reproducible paired-opening schedules with reversed colors.
- Durable run manifests and game-start accounting.
- Interrupted tournament recovery and complete-pair preservation.
- Valid pair-aware statistical reporting.
- Reproducible evidence and resource accounting.

Preserve compatibility with existing fixed-movetime workflows, historical evidence readers and supported Go tooling.

Validate runner behavior using controlled Go UCI peers, deterministic fixtures, independent replay and bounded integration tests.

Verify that interrupted runs can resume without losing valid completed evidence, replacing genuine engine failures, duplicating completed pairs or resetting computational budgets.

Validate the approved statistical methodology against hand-checkable examples, published reference results and bounded Go simulations.

Do not introduce a complex statistical framework when a simpler validated implementation meets the approved requirements.

## 6. Establish pondering foundations

Implement the search-session ownership and time-management foundations specified for Stage 2.

Isolate search lifecycle, cancellation, clock ownership and worker state sufficiently to support genuine UCI pondering in Stage 5.

Preserve ordinary search behavior and the existing legacy pondering behavior through deterministic UCI transcript and fixed-depth parity tests.

Verify concurrency safety, responsive cancellation, correct bestmove behavior and clean worker shutdown.

Do not implement the final work-preserving ponderhit transition, new Ponder option or predicted opponent reply output during this stage.

Genuine default-disabled pondering remains a mandatory Stage 5 feature and independent release qualification requirement.

## 7. Qualify the experimental environment

Follow the approved benchmark protocol and opening-family independence requirements.

Select and pin an appropriately licensed opening source. Verify provenance, ancestry, transposition handling, historical exclusions and sufficient independent family capacity.

Establish the development, confirmation and final qualification opening allocations.

Reserve and seal the 192-family final qualification schedule without playing, inspecting outcomes from or tuning against the final holdout.

Run bounded development-only identity pilots to establish:

- Clock accuracy and reliability.
- Independent replay correctness.
- Practical M2 benchmark throughput.
- Appropriate game concurrency.
- CPU and host wall-time consumption.
- Search latency and clock tails.
- Memory usage.
- Paired score variance and statistical limitations.
- Feasibility of the protected Stage 6 qualification campaign.

Begin with the approved single-slot configuration. Investigate a second slot only when justified by measured throughput and resource constraints.

Qualify the proposed 5+0.05 screening and 10+0.1 confirmation profiles. Perform separately scoped practical-clock safety checks where required by the roadmap.

Do not silently weaken statistical gates, opening independence or qualification requirements to accommodate measured throughput.

If adequate campaign capacity cannot be established within the approved constraints, document the measurements, blocker and recommended options for owner review.

## 8. Computational budgets and autonomous execution

The authorized Stage 2 ceilings are:

- 6 aggregate local CPU-hours.
- 4 benchmark host wall-hours.
- 512 total engine game starts.

These are maximums, not consumption targets.

Do not borrow resources from Stage 3 or subsequent stages. Protect the entire Stage 6 qualification reserve.

Account for aborted games, failed attempts, recovery runs and substantial computational validation workloads according to the roadmap.

Estimate resource requirements before launching jobs. Enforce bounded execution and preserve sufficient capacity for required verification and handoff.

Operate autonomously within the approved scope and budgets. Do not request approval for routine engineering decisions, focused tests or recoverable experimental failures.

Do not terminate unrelated processes or change live bot configurations. If background workloads compromise controlled measurements, report the limitation and defer affected measurements rather than presenting contaminated evidence as qualified.

Persist incremental progress and computational accounting so a context interruption or usage-limit interruption does not require repeating completed work.

## 9. Stage boundaries

Do not begin competitive strength development.

Do not implement speculative search or evaluation improvements, including quiet history, late-move reductions, pawn structure, mobility or other Stage 3 and Stage 4 candidates.

Necessary correctness fixes and approved lifecycle refactoring are permitted, but must be independently justified and validated.

Do not:

- Rewrite the engine or chess backend wholesale.
- Replace the custom Go tournament runner.
- Implement genuine pondering beyond the authorized lifecycle foundations.
- Consume the final qualification holdout.
- Start live Lichess games.
- Access or modify production Raspberry Pi systems.
- Publish a release.
- Proceed to Stage 3.

## 10. Qualification and deliverables

Complete the Stage 2 gate defined by the approved roadmap.

Run applicable normal, race and vet checks in both Go modules, pure-Go build checks, independent correctness validation, runner validation and evidence audits.

Freeze the accepted Stage 2 playing baseline, validated tools, opening commitments, benchmark profiles and reproducible runbook.

Update AGENTS.md and supporting documentation only where necessary to reflect the completed implementation and validated procedures.

Preserve historical evidence, documentation mappings, provenance and existing repository writing conventions.

Prepare a compact, durable Stage 3 handoff covering:

- Exact baseline source and binary identities.
- Implemented correctness fixes and their playing-behavior implications.
- Tournament runner improvements.
- Independent validation results.
- Statistical methodology and validation.
- Benchmark commands and qualified host profiles.
- Opening allocations and final holdout commitment.
- Pondering lifecycle foundations.
- Actual CPU-hours, host wall-hours and game starts consumed.
- Remaining limitations and unresolved risks.
- Prioritized Stage 3 starting actions.

Commit the authorized changes, push development/v2-stage-2 and open one focused pull request against main.

Provide a concise completion report with the PR link, verification results, measured resource consumption, implementation summary and explicit Stage 2 gate status.

If any required gate remains unresolved, report the stage as blocked or incomplete rather than weakening the gate or claiming success.

Do not merge the pull request.

Do not begin Stage 3.

Stop at the Stage 2 owner review gate.  Other chess workloads may be running on the Mac. Continue implementation and functional testing autonomously. Notify me when exclusive access to the machine is necessary for controlled benchmarking and performance qualification. Do not terminate unrelated processes yourself.

## Stage 3 — Search and Go-native Performance

Starting main commit: `42a03a6da2531107ca3f3cde72e05b3e22733491` (merged PR #45).

Begin Stage 3 of the Pandafish v2.0 development project: Search and Go-native Performance.

This is a fresh Codex context using GPT-6.2-Sol at High reasoning effort.

I explicitly authorize Stage 3 implementation, autonomous experimentation, local testing, bounded computational experiments, documentation updates, commits, pushing the dedicated branch and opening the Stage 3 pull request.

## 1. Establish context and scope

Verify that Stage 2 PR #45 has been merged and that the current main branch contains the accepted Stage 2 implementation, qualification evidence and handoff.

Read AGENTS.md, PANDAFISH_V2_ROADMAP.md, PROMPTS.md, docs/RESEARCH_CHECKPOINT.md, docs/STAGE_2.md, docs/REPOSITORY_AUDIT_V2.md and the relevant linked research, engine, benchmarking and release documentation.

Treat the approved roadmap, benchmark protocol and Stage 2 handoff as authoritative.

Create development/v2-stage-3 from the verified merged main baseline. Record the exact starting commit and this prompt in the existing prompt ledger.

Freeze the accepted Stage 2 playing engine and qualified tournament runner. Verify their reproducible source and binary identities.

Preserve the original Pandafish v1.0 reference for final qualification.

Stage 3 is exclusively concerned with evidence-driven search improvements and Go-native performance optimization.

## 2. Preserve Pandafish's identity

Maintain the strict Go-only requirements established in AGENTS.md.

All first-party engine, tooling, testing, benchmarking and research source must remain Go. Production builds must use CGO_ENABLED=0.

Preserve the existing engine architecture, chess backend, custom Go tournament runner and research infrastructure.

Reuse existing tools and qualified procedures. Do not replace the native tournament runner or introduce redundant orchestration systems.

Delegate deterministic execution, measurement, statistical analysis and evidence processing to Go.

Reserve model reasoning for hypothesis selection, implementation, diagnosis and interpretation.

Avoid unnecessary rewrites and speculative architectural complexity.

## 3. Establish current performance and rank opportunities

Begin with bounded fixed-work profiling and opportunity measurements on the accepted Stage 2 engine using development-only inputs.

Investigate the actual search and performance limitations rather than assuming that a previously successful Pandamizu technique will necessarily improve Pandafish.

Review the ranked opportunities, historical failed attempts and relevant Pandamizu research.

Potential candidates include:

- Low-cost quiet-cutoff history.
- Guarded late-move reductions.
- Search ordering improvements.
- Go-native allocation and memory efficiency.
- Exact-work search or move-generation optimizations.

These are investigation leads, not an implementation checklist.

For previously unsuccessful or mixed mechanisms, establish a materially changed rationale supported by current measurements before attempting another implementation.

Rank opportunities by expected practical benefit, correctness risk, implementation complexity and computational validation cost.

Prefer mechanisms with demonstrated activation and sufficient potential benefit.

Do not repeat broad research already completed in Stage 1 unless a specific engineering question requires it.

## 4. Conduct autonomous, bounded experiments

Investigate at most three ranked hypotheses according to the approved roadmap.

For each hypothesis:

1. Preregister the mechanism, rationale, frozen baseline, expected benefit, correctness boundaries, adverse cases, primary metrics, acceptance criteria and computational budget.

2. Implement the smallest coherent Go-native change capable of testing the hypothesis.

3. Run focused correctness, regression, tactical and search-behavior checks.

4. Measure actual activation, computational cost and relevant performance characteristics.

5. Advance only promising candidates to the approved competitive screening protocol.

6. Preserve all evidence, including failed, interrupted and inconclusive experiments.

7. Promote only changes that meet their predeclared criteria.

8. Restore the last accepted playing baseline when a candidate fails qualification.

Reassess priorities after each meaningful result.

Do not endlessly tune an unsuccessful mechanism, repeat unchanged candidates to obtain a preferred outcome, or retrospectively modify acceptance criteria.

Keep exact-work efficiency improvements distinct from search changes that alter playing behavior.

Exact-work optimizations must establish the required search parity and meaningful performance improvement under the approved protocol. Do not present them as measured Elo gains without independent strength evidence.

## 5. Competitive testing and qualification

Use the qualified Go tournament runner, approved Stage 2 host profiles and assigned Stage 3 opening families.

Follow the existing benchmark protocol without weakening its requirements.

The approved primary development profiles are:

- Screening: 32 opening pairs, 64 games, at 5+0.05. Require at least 53% score and all applicable correctness and reliability criteria to advance.
- Independent confirmation: 128 fresh opening pairs, 256 games, at 10+0.1. Require an observed score of at least 55% and the lower bound of the predeclared paired 95% confidence interval above 50%.

Use the qualified one-slot or two-slot screening profile as appropriate. Use the qualified two-slot confirmation profile.

Plan one full independent confirmation campaign by default.

Do not pool screening and confirmation results, extend fixed samples in response to outcomes, repeatedly inspect interim confidence intervals for promotion decisions, or reuse consumed confirmation families.

If multiple behavior-changing improvements are retained, reserve an appropriate independent integrated comparison against the Stage 3 entry baseline before additional promotions.

Preserve all genuine engine failures and independently replay every counted competitive game.

Use slower or independent-opponent comparisons only when justified by the approved protocol and remaining resources.

Pandatran and Pandamizu remain optional benchmark opponents, not mandatory strength targets.

Keep pondering disabled in controlled strength benchmarks.

## 6. Controlled hardware conditions

Use the qualified Apple Silicon M2 benchmark environment established in Stage 2.

Before controlled profiling, performance measurements or competitive matches, verify that:

- The Mac is connected to AC power.
- Low Power Mode is disabled.
- No competing heavy workloads are active.
- The intended concurrency and resource settings match the qualified profile.
- Host conditions are suitable for reproducible measurements.

Do not terminate unrelated processes yourself.

If competing workloads are present, continue safe implementation and functional testing where practical and notify me when exclusive access is required.

Do not present measurements collected under materially contaminated conditions as qualified evidence.

Preserve the Stage 2 clock, replay, recovery and resource-accounting requirements.

## 7. Computational budgets and stopping conditions

The authorized Stage 3 ceilings are:

- 12 aggregate local CPU-hours.
- 6 benchmark host wall-hours.
- 1,200 total game starts.

These are maximums, not consumption targets.

Account for substantial profiling, computational validation, screening, confirmation, failed attempts, fixtures and recovery according to the approved roadmap.

Do not borrow resources from subsequent stages or carry forward unused Stage 2 resources without explicit authorization.

Protect the entire Stage 6 qualification reserve.

Keep the encrypted final qualification schedule sealed and unplayed. Do not access its decryption key or use final qualification families for development.

Follow the approved stopping conditions, including the Stage 3 maximum of three ranked hypotheses.

Stop when planned objectives are complete, the next experiment cannot fit the remaining budget, a material correctness or measurement defect remains unresolved, or additional experimentation is no longer justified.

An unchanged accepted baseline with well-documented negative results is a valid Stage 3 outcome.

Persist incremental progress, immutable evidence and cumulative computational accounting so a context or usage-limit interruption does not reset work or budgets.

Operate autonomously within the authorized scope. Do not request approval for routine engineering decisions, failed experiments or ordinary progression through the approved protocol.

## 8. Preserve correctness and stage boundaries

Maintain the Stage 2 correctness improvements, UCI behavior, search-session ownership, independent replay capabilities and tournament recovery guarantees.

Run appropriate regression tests in both Go modules.

Do not implement evaluation improvements reserved for Stage 4, including new pawn structure, mobility or king-safety evaluation terms.

Do not implement genuine UCI pondering during this stage. Preserve its established lifecycle foundations for Stage 5.

Do not introduce Chess960, NNUE, parallel search, personality development or unrelated features.

Do not undertake wholesale architecture changes.

Do not start live Lichess games, access production Raspberry Pi systems, modify bot configurations, publish a release or proceed to Stage 4.

## 9. Qualification and deliverables

Complete the Stage 3 gate defined in the approved roadmap.

All retained changes must satisfy their predeclared acceptance criteria, correctness or exact-work parity requirements, applicable independent competitive confirmation and relevant UCI regression tests.

Run applicable normal, race and vet checks in both Go modules, pure-Go builds, independent validation and evidence audits.

Freeze the accepted Stage 3 playing baseline and record its exact source and binary identities.

Preserve rejected and inconclusive experiments, raw evidence, historical documentation mappings and provenance.

Update the roadmap, experiment records, research checkpoint and supporting documentation where necessary.

Prepare a compact, durable Stage 4 handoff covering:

- Stage 3 starting and accepted baseline identities.
- Current search and performance findings.
- Ranked hypotheses and their rationale.
- Implemented and retained changes.
- Rejected and inconclusive experiments.
- Correctness and UCI regression results.
- Performance measurements and competitive match results.
- Pair-aware statistical evidence and limitations.
- Integrated comparison results where applicable.
- Actual computational budget consumption.
- Consumed and remaining opening allocations.
- Remaining risks and prioritized Stage 4 starting actions.

Commit the authorized changes, push development/v2-stage-3 and open one focused pull request against main.

Provide a concise completion report with the PR link, actual outcomes, measured resource consumption, verification results and explicit Stage 3 gate status.

Distinguish measured strength improvements, exact-work performance improvements, correctness changes and unsuccessful experiments.

If the gate remains unresolved, report the blocker rather than weakening the requirements or claiming success.

Do not merge the pull request.

Do not begin Stage 4.

Stop at the Stage 3 owner review gate.

## Stage 4 — Evaluation Improvements

Starting main commit: `384f677f2c0d326684623fb3c4309fbe0f81da78` (merged PR #46).

Begin Stage 4 of the Pandafish v2.0 development project: Evaluation Improvements.

This is a fresh Codex context using GPT-6.2-Sol at High reasoning effort.

I explicitly authorize Stage 4 implementation, autonomous experimentation, local testing, bounded computational experiments, documentation updates, commits, pushing the dedicated branch and opening the Stage 4 pull request.

## 1. Establish context and scope

Verify that Stage 3 PR #46 has been merged and that the current main branch contains the accepted Stage 3 handoff and research evidence.

Read AGENTS.md, PANDAFISH_V2_ROADMAP.md, PROMPTS.md, docs/RESEARCH_CHECKPOINT.md, docs/STAGE_2.md, docs/STAGE_3.md, docs/REPOSITORY_AUDIT_V2.md and the relevant linked research, engine, benchmarking and release documentation.

Treat the approved roadmap, benchmark protocol and latest handoff as authoritative.

Create development/v2-stage-4 from the verified merged main baseline. Record the exact starting commit and this prompt in the existing prompt ledger.

Freeze the accepted Stage 3 playing engine, which retains the Stage 2 playing baseline, and the qualified tournament runner. Verify their reproducible source and binary identities.

Preserve the original Pandafish v1.0 reference for final qualification.

Stage 4 is exclusively concerned with improving Pandafish's evaluation and positional understanding through evidence-driven, Go-native development.

## 2. Preserve Pandafish's identity

Maintain the strict Go-only requirements established in AGENTS.md.

All first-party engine, tooling, testing, benchmarking and research source must remain Go. Production builds must use CGO_ENABLED=0.

Preserve the existing engine architecture, chess backend, custom Go tournament runner and research infrastructure.

Reuse existing tools and qualified procedures. Delegate deterministic execution, measurement, statistical analysis and evidence processing to Go.

Reserve model reasoning for hypothesis selection, implementation, diagnosis and interpretation.

Avoid unnecessary rewrites, duplicate infrastructure and speculative complexity.

Do not approach evaluation development as a direct port of Pandamizu.

## 3. Diagnose evaluation weaknesses and rank opportunities

Audit the current Pandafish material-and-placement evaluation, existing positional terms, score scales, phase handling, computational cost and interactions with search.

Use development-only positions, historical games, existing research evidence and appropriately bounded independent reference analysis to identify meaningful evaluation failure classes.

Distinguish evaluation weaknesses from insufficient search depth, tactical errors, move-ordering limitations and time-management behavior.

Review Pandamizu's relevant research and experimental evidence:

https://github.com/philyawj/Pandamizu

Pay particular attention to its successfully promoted tapered pawn-structure and pawn-safe mobility improvements, as well as unsuccessful or inconclusive evaluation experiments.

The historical Pandamizu results provide promising research leads, not evidence that equivalent mechanisms will improve Pandafish.

The leading Stage 4 candidates are:

- A small tapered pawn-structure term.
- A computationally efficient pawn-safe mobility term.

Other focused evaluation improvements may be investigated if current evidence supports a higher expected benefit.

Determine which mechanisms are already implemented, which have previously failed, and which have sufficient activation and plausible practical benefit in Pandafish's architecture.

Rank candidates by expected playing-strength benefit, computational cost, implementation complexity, correctness risk and validation cost.

Prefer modest, interpretable evaluation changes with coherent score scales rather than a broad evaluation rewrite.

## 4. Conduct autonomous, bounded evaluation experiments

Follow the approved experimental workflow and stopping conditions.

For each hypothesis:

1. Preregister the mechanism, diagnosed failure class, rationale, frozen baseline, expected benefit, evaluation scale, correctness boundaries, adverse cases, primary metrics, acceptance criteria and computational budget.

2. Implement the smallest coherent Go-native evaluation change capable of testing the hypothesis.

3. Validate applicable symmetry, mirrored ranks, color orientation, phase transitions, endgame behavior, position-state consistency and tactical boundaries.

4. Measure activation, evaluation cost, allocation behavior, search throughput and practical computational overhead.

5. Use development-only diagnostics to determine whether the mechanism addresses the intended failure class.

6. Advance promising candidates to the approved competitive screening protocol.

7. Independently confirm candidates that satisfy the screening requirements.

8. Preserve all evidence, including negative, adverse, interrupted and inconclusive results.

9. Restore the last accepted playing baseline whenever a candidate fails qualification.

Choose reasonable evaluation weights before competitive testing. Do not broadly fit weights, sweep large parameter spaces or repeatedly retune candidates to obtain favorable results.

Keep evaluation terms isolated sufficiently to attribute their effects.

If a mechanism has previously failed, establish a materially changed rationale before reconsidering it.

Reassess priorities after each meaningful result.

## 5. Pursue meaningful strength development

Stage 3 completed successfully from a methodological perspective but produced no promoted playing-strength improvement. The accepted engine remains the Stage 2 playing baseline.

The primary objective of Pandafish v2.0 remains a demonstrably stronger engine than Pandafish v1.0.

Stage 4 represents an important opportunity to improve practical playing strength, particularly given the current evaluator's relative simplicity.

Be resource-conscious, but do not prematurely conclude that all promising evaluation opportunities are exhausted based solely on limited surrogate measurements or historical failures under different conditions.

Where a candidate has meaningful activation, acceptable computational cost, sound correctness boundaries and a plausible practical benefit, use the approved bounded competitive screening process to test its actual playing strength.

Do not require certainty of improvement before an inexpensive screen; screening exists to resolve that uncertainty.

Make a reasonable effort to investigate the highest-value candidates, particularly tapered pawn structure and pawn-safe mobility where justified.

Continue autonomously within the approved scope until the evidence supports a promotion, the ranked opportunities are reasonably exhausted, or the approved stopping conditions are reached.

Do not manufacture positive results, weaken gates, force unjustified experiments or consume resources merely because they are available.

An unchanged accepted baseline remains a valid Stage 4 outcome, provided the research and stopping rationale are substantive and well documented.

## 6. Competitive testing and qualification

Use the qualified Go tournament runner, approved Stage 2 host profiles and assigned Stage 4 opening families.

Follow the existing benchmark protocol without weakening its requirements.

The approved primary development profiles are:

- Screening: 32 opening pairs, 64 games, at 5+0.05. Require at least 53% score and all applicable correctness and reliability criteria to advance.
- Independent confirmation: 128 fresh opening pairs, 256 games, at 10+0.1. Require an observed score of at least 55% and the lower bound of the predeclared paired 95% confidence interval above 50%.

Use the qualified one-slot or two-slot screening profile as appropriate. Use the qualified two-slot confirmation profile.

Plan one full independent confirmation campaign by default.

Do not pool screening and confirmation results, extend fixed samples in response to outcomes, repeatedly inspect interim confidence intervals for promotion decisions, or reuse consumed opening families.

If multiple evaluation improvements are retained, reserve an appropriate independent integrated comparison against the Stage 4 entry baseline before additional promotions.

Do not assume that individually successful evaluation terms combine additively.

Assess interactions between evaluation changes, search behavior, computational cost and practical equal-time strength.

Preserve all genuine engine failures and independently replay every counted competitive game.

Use slower or independent-opponent comparisons only when justified by the approved protocol and remaining resources.

Pandatran and Pandamizu remain optional benchmark opponents, not mandatory strength targets.

Keep pondering disabled in controlled strength benchmarks.

## 7. Controlled hardware conditions

Use the qualified Apple Silicon M2 benchmark environment established in Stage 2.

Before controlled profiling, performance measurements or competitive matches, verify that:

- The Mac is connected to AC power.
- Low Power Mode is disabled.
- No competing heavy workloads are active.
- The intended concurrency and resource settings match the qualified profile.
- Background system activity does not materially compromise reproducibility.

Do not terminate unrelated processes or change system settings yourself.

If competing workloads are present, continue safe implementation and functional testing where practical and notify me when exclusive access is required.

Do not present measurements collected under materially contaminated conditions as qualified evidence.

Preserve the Stage 2 clock, replay, recovery and resource-accounting requirements.

## 8. Computational budgets and stopping conditions

The authorized Stage 4 ceilings are:

- 12 aggregate local CPU-hours.
- 6 benchmark host wall-hours.
- 1,200 total game starts.

These are maximums, not consumption targets.

Account for substantial profiling, computational validation, screening, confirmation, failed attempts, fixtures and recovery according to the approved roadmap.

Do not borrow resources or opening allocations from other stages without explicit authorization.

Protect the entire Stage 6 qualification reserve.

Keep the encrypted final qualification schedule sealed and unplayed. Do not access its decryption key or use final qualification families for development.

Follow the approved stopping conditions, including the rule concerning three consecutive unsuccessful preregistered strength hypotheses.

Stop when planned objectives are complete, the next experiment cannot fit the remaining budget, a material correctness or measurement defect remains unresolved, or further experimentation is no longer justified.

Persist incremental progress, immutable evidence and cumulative computational accounting so a context or usage-limit interruption does not reset work or budgets.

Operate autonomously within the authorized scope. Do not request approval for routine engineering decisions, failed experiments or ordinary progression through the approved protocol.

## 9. Preserve correctness and stage boundaries

Maintain the Stage 2 correctness improvements, UCI behavior, search-session ownership, independent replay capabilities and tournament recovery guarantees.

Preserve the accepted Stage 3 search behavior except where evaluation changes naturally affect search decisions.

Do not reintroduce rejected Stage 3 optimizations or begin a separate search-development campaign.

Necessary narrow supporting changes may be made only where directly required by the evaluation mechanism and independently justified and tested.

Do not implement genuine UCI pondering during this stage. Preserve its established lifecycle foundations for Stage 5.

Do not introduce NNUE, Chess960, parallel search, personality development or unrelated features.

Do not undertake a wholesale engine, evaluation or chess-backend rewrite.

Do not start live Lichess games, access production Raspberry Pi systems, modify bot configurations, publish a release or proceed to Stage 5.

## 10. Qualification and deliverables

Complete the Stage 4 gate defined in the approved roadmap.

All retained evaluation changes must pass their applicable invariants, correctness requirements, predeclared acceptance criteria and independent competitive qualification.

Run applicable normal, race and vet checks in both Go modules, pure-Go builds, independent validation, UCI regression checks and evidence audits.

Freeze the accepted Stage 4 playing baseline and record its exact source and binary identities.

Preserve rejected and inconclusive experiments, raw evidence, historical documentation mappings and provenance.

Update the roadmap, experiment records, research checkpoint and supporting documentation where necessary.

Prepare a compact, durable Stage 5 handoff covering:

- Stage 4 starting and accepted baseline identities.
- Diagnosed evaluation weaknesses.
- Ranked hypotheses and their rationale.
- Implemented and retained evaluation terms.
- Evaluation scales and phase behavior.
- Rejected and inconclusive experiments.
- Correctness, symmetry and tactical regression results.
- Computational overhead and performance measurements.
- Competitive match results and pair-aware statistical evidence.
- Integrated comparison results where applicable.
- Actual computational budget consumption.
- Consumed and remaining opening allocations.
- Remaining risks and prioritized Stage 5 starting actions.

Explicitly assess whether the accepted engine now has credible evidence of competitive improvement relative to the original v1.0 release, distinguishing direct evidence from indirect evidence and unverified expectations.

If no meaningful strength improvement has qualified across Stages 3 and 4, identify the most promising remaining research opportunities and whether a separately authorized competitive research extension would be justified before final release qualification.

Do not begin that extension yourself.

Commit the authorized changes, push development/v2-stage-4 and open one focused pull request against main.

Provide a concise completion report with the PR link, actual outcomes, measured resource consumption, verification results and explicit Stage 4 gate status.

Distinguish measured strength improvements, correctness changes, computational costs and unsuccessful experiments.

If the gate remains unresolved, report the blocker rather than weakening the requirements or claiming success.

Do not merge the pull request.

Do not begin Stage 5.

Stop at the Stage 4 owner review gate.
