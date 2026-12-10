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

# Pandafish v2.0 — Stage 4B: Extended Autonomous Competitive Research and Development

Begin a newly authorized Stage 4B of the Pandafish v2.0 development project.

This is a fresh Codex context using GPT-6.2-Sol at High reasoning effort.

I explicitly authorize an extensive, ambitious, autonomous research, engineering and competitive experimentation campaign to substantially improve Pandafish's playing strength.

I authorize research, external reference inspection, implementation, architectural improvements within the boundaries below, iterative experimentation, local computation, controlled engine tournaments, documentation updates, commits, pushing the dedicated branch and opening the Stage 4B pull request.

## 1. Why this additional stage exists

Stages 1 through 4 established excellent research infrastructure, correctness foundations, reproducibility, documentation and experimental methodology.

However, they have produced no demonstrated competitive strength improvement over the original Pandafish v1.0 release.

Stage 3 rejected an exact-work optimization that achieved a 2.09% improvement against a 5% performance threshold. Other search candidates were deferred without competitive testing.

Stage 4 tested two isolated evaluation mechanisms:

- Tapered passed pawns: 52.34% over 64 games.
- Pawn-safe minor mobility: 50.78% over 64 games.

Neither advanced to independent confirmation.

Across Stages 3 and 4, only 128 competitive games were played, despite extensive available computational capacity.

The previous stages were scientifically disciplined but excessively conservative in their exploration of potential improvements.

I want this stage to meaningfully change that approach.

Pandafish v2.0 should not merely be Pandafish v1.0 with improved infrastructure, documentation and pondering.

The central objective of this stage is to produce a substantially stronger chess engine through sustained, creative, evidence-driven engineering.

Do not confuse compliance with the research procedure with accomplishment of the competitive objective.

## 2. Establish context and amend the roadmap

Verify that Stage 4 PR #47 has been merged and that current main contains all accepted Stage 1–4 work.

Read:

- AGENTS.md
- PANDAFISH_V2_ROADMAP.md
- PROMPTS.md
- docs/RESEARCH_CHECKPOINT.md
- docs/REPOSITORY_AUDIT_V2.md
- docs/STAGE_2.md
- docs/STAGE_3.md
- docs/STAGE_4.md
- Relevant linked engine, benchmarking, research, evidence and release documentation.

Review the actual engine source and the historical experiments relevant to the new campaign.

Create development/v2-stage-4b from the verified merged main baseline.

Record this exact prompt in the existing prompt ledger.

Freeze the Stage 4 accepted engine, qualified tournament runner and original Pandafish v1.0 reference.

Amend the roadmap and active research instructions to incorporate this explicitly authorized Stage 4B extension between Stages 4 and 5.

This authorization supersedes the previous narrow separation between search and evaluation research for this stage only.

It also supersedes the previous three-hypothesis stopping limit, single-confirmation default and overly restrictive development screening procedure, subject to the new requirements below.

Do not weaken historical gates retroactively or alter recorded experiment outcomes.

Stage 5 and Stage 6 retain their existing requirements.

## 3. Competitive objectives

The mandatory project objective remains demonstrably outperforming the original Pandafish v1.0.

For Stage 4B, aim considerably higher than a marginal improvement.

An independently verified score of 60–70% against original v1.0 at equal time would be an excellent outcome. Stronger results are welcome.

This is an aspirational development target, not a mandatory statistical threshold or permission to continue indefinitely.

Pandatran and Pandamizu should be useful independent benchmark opponents, diagnostic references and optional competitive milestones.

Beating them is not a mandatory requirement, but their substantially stronger performance demonstrates that additional playing-strength potential is worth investigating.

Do not assume that Pandafish's current architecture is already near its practical strength ceiling.

## 4. Preserve the Go-native identity

Pandafish must remain entirely Go.

All first-party engine, tooling, testing, benchmarking, research and diagnostic source must remain Go.

Production builds must use CGO_ENABLED=0.

Preserve the existing custom Go tournament runner and research infrastructure. Extend them only when needed for reliable experimentation.

Do not replace the engine with another engine, directly port Pandamizu, introduce foreign-language production components or depend on an external chess engine for playing decisions.

Pinned external executables remain permitted for independent development validation and benchmarking.

Preserve Pandafish's own architectural identity, but do not treat every existing internal implementation decision as immutable.

Substantial localized architectural improvements are explicitly authorized where evidence supports their value.

## 5. Conduct extensive research before and during implementation

Perform a substantive comparative research investigation into how stronger classical chess engines achieve their playing strength.

Review Pandamizu's complete relevant development history, successful and unsuccessful mechanisms, experiment evidence and final architecture:

https://github.com/philyawj/Pandamizu

Review Pandatran's research, architecture and performance improvements:

https://github.com/philyawj/Pandatran

Study additional relevant open-source chess engines, particularly strong handcrafted-evaluation engines and engines with architectures that offer useful lessons for Go.

Potential references include Stockfish's search techniques, historical classical evaluation designs, Arasan, Ethereal's handcrafted evaluation history, strong Go chess engines, Chess Programming Wiki and relevant technical literature.

Select references based on actual relevance rather than treating this as a fixed reading list.

Inspect relevant source implementations, not merely high-level feature descriptions. Respect licenses and source attribution. Develop independent Go-native implementations rather than copying incompatible source.

Research should include:

- Search architecture and selective search.
- Effective branching factor.
- Move ordering and history heuristics.
- Transposition-table design and utilization.
- Repetition-aware search and cache semantics.
- Quiescence and tactical extensions.
- Position representation and state transitions.
- Handcrafted positional evaluation.
- Incremental evaluation opportunities.
- Go-specific memory, allocation and CPU performance.
- Practical time management.
- Interactions between search, evaluation and computational efficiency.
- Experimental methodology for detecting chess-engine strength improvements.

Identify architectural differences between Pandafish and substantially stronger engines that plausibly explain their performance gap.

Investigate why mechanisms successful in Pandamizu or other engines have previously failed in Pandafish.

A previous failed implementation does not establish that the underlying technique is inherently unsuitable. Determine whether the failure was caused by implementation cost, incorrect integration, overly conservative activation, unfavorable parameterization, interactions with other mechanisms, inadequate sample size or a genuinely ineffective idea.

Do not repeat unchanged experiments merely because they failed previously.

Maintain a ranked research agenda that evolves as evidence accumulates.

## 6. Diagnose the actual engine rather than relying on isolated surrogates

Use a combination of:

- Controlled fixed-depth and timed searches.
- CPU and allocation profiling.
- Search-tree instrumentation.
- Historical and newly generated development games.
- Independent Stockfish reference analysis.
- Tactical and endgame suites.
- Positional failure cases.
- Comparisons against Pandatran and Pandamizu where informative.
- Actual competitive tournament results.

Investigate why Pandafish loses games, fails to recognize positional advantages, reaches insufficient search depths or makes inferior decisions under practical clocks.

Consider whether historical research has focused disproportionately on very narrow mechanisms with insufficient potential impact.

Identify opportunities capable of producing meaningful improvements, rather than concentrating exclusively on incremental code optimizations.

The fact that Pandafish has a sophisticated implementation of several search mechanisms does not necessarily mean those mechanisms are effective or optimally integrated.

Challenge existing assumptions using evidence.

## 7. Broad implementation authority

Unlike Stages 3 and 4, Stage 4B is not restricted to either search or evaluation.

You may investigate and implement substantial improvements across both areas and their interactions.

Potential research directions include, but are not limited to:

### Search

- Quiet cutoff history and broader history-based move ordering.
- Guarded late-move reductions.
- Conservative null-move pruning.
- Futility and reverse futility pruning.
- Aspiration windows.
- Principal variation search refinement.
- Transposition-table sizing, replacement, entry semantics and search integration.
- More effective tactical move ordering.
- Quiescence improvements.
- Selective search extensions and reductions.
- Search depth and branching-factor improvements.
- Practical time allocation and iteration management.

### Evaluation

- Coherent tapered evaluation.
- Improved piece-square tables.
- Phase-dependent material and positional values.
- Passed, isolated, doubled, backward and connected pawn terms.
- Rook activity and open or semi-open files.
- Bishop pair and minor-piece coordination.
- Pawn-safe and broader piece mobility.
- King safety and shelter.
- Threats, piece safety and positional activity.
- Endgame evaluation and scaling.
- Low-cost contextual evaluation.
- Incremental evaluation where justified.

### Go-native architecture and efficiency

- More efficient search-state representation.
- Reduced allocation and garbage-collection pressure.
- Cache-friendly data structures.
- More efficient attack and move-generation queries.
- Search-critical state ownership.
- Incremental hashing and repetition bookkeeping.
- More efficient evaluation data access.
- Hot-path specialization.
- Removal of unnecessary repeated work.
- Localized refactoring that enables stronger search mechanisms at acceptable cost.

These are research directions, not a mandatory implementation checklist.

You have authority to identify better approaches independently.

Substantial localized changes are allowed when profiling, comparative research or competitive evidence demonstrates their potential.

Do not undertake a wholesale rewrite or introduce NNUE, Chess960, parallel search or unrelated feature development during this stage.

## 8. Allow coherent combinations and iterative development

The previous requirement to investigate narrowly isolated changes remains useful for attribution, but it must not prevent meaningful engineering progress.

You are explicitly authorized to investigate coherent packages of related improvements where their interactions are important.

For example, a coordinated selective-search package, a coherent tapered evaluation package or a combination of improved ordering and reductions may be treated as a single preregistered experimental hypothesis.

Use component-level tests, controlled comparisons and selective ablations where useful to understand why a package succeeds or fails.

Do not require every small component of a coherent package to independently demonstrate a statistically significant Elo gain before investigating the package.

You may establish provisional exploratory branches and stacks of promising changes that have not individually passed the production promotion gate.

These are development candidates, not accepted playing baselines.

Clearly distinguish:

- Frozen accepted baseline.
- Experimental branch.
- Provisional integrated candidate.
- Independently qualified promotion.

A promising exploratory result may justify further refinement, investigation or integration.

A failed experiment may justify a materially different implementation of the same underlying mechanism if the new hypothesis addresses the diagnosed failure.

Targeted parameter calibration and bounded tuning are authorized where supported by a concrete hypothesis and development-only evidence.

Avoid blind parameter sweeps, repeated testing until a favorable result appears or uncontrolled accumulation of speculative changes.

The goal is to build a stronger engine, not merely to complete a sequence of disconnected experiments.

## 9. Revise development screening prospectively

Review the previous 32-pair screening protocol critically.

The Stage 4 passed-pawn candidate missed the 53% advancement threshold by half a game point while its confidence interval remained extremely wide.

Such a result is insufficient for promotion, but it also does not establish that the mechanism is ineffective.

For Stage 4B, establish a more informative, flexible and statistically defensible exploratory testing protocol before running new competitive experiments.

You may use:

- Larger initial development screens.
- Smaller exploratory screens followed by prospectively defined follow-up tests.
- Properly implemented sequential testing.
- Different development time controls.
- Independent follow-up samples for promising borderline results.
- Direct comparisons against the original v1.0 engine.
- Independent opponent comparisons where they provide meaningful diagnostic value.

Retain the qualified 5+0.05 and 10+0.1 profiles as the primary available profiles.

Use 10+0.1 or slower development checks where a short-clock screen may obscure a mechanism's value and the budget permits.

New profiles or concurrency settings require appropriate qualification before their results support a strength claim.

Define advancement, rejection, continuation and promotion rules before the relevant games.

Do not automatically reject a promising mechanism solely because a noisy exploratory result narrowly misses an arbitrary point-estimate threshold.

Borderline candidates with sound correctness, acceptable costs and a plausible mechanism may receive additional independent testing under the new predeclared protocol.

Do not retroactively promote the previous Stage 4 candidates.

Reconsidering those mechanisms requires new authorization under this Stage 4B protocol, fresh evidence and a justified new research plan.

Do not reuse consumed confirmation families, extend fixed-sample tests in response to outcomes or manufacture statistical significance through repeated comparisons.

Preserve the existing production strength-promotion requirement of an observed score of at least 55% and a paired 95% lower score bound above 50%, with appropriate multiplicity handling when necessary.

Smaller promising effects may remain in explicitly experimental candidates for subsequent integrated testing.

The final Stage 6 qualification requirements remain unchanged.

## 10. Sustained autonomous experimentation

I want this to be an extensive engineering campaign, not a short audit followed by one or two conservative experiments.

You are authorized to pursue multiple cycles of:

1. Research and diagnosis.
2. Hypothesis selection.
3. Implementation.
4. Correctness validation.
5. Performance measurement.
6. Competitive testing.
7. Result interpretation.
8. Refinement or rejection.
9. Candidate integration.
10. Independent qualification.

Continue developing and testing promising candidates rather than stopping at the first failed attempt.

As a planning expectation, investigate approximately 6–10 substantive hypotheses or experimental packages, with multiple competitive screens where technically justified.

This is not a rigid quota. A complex, promising research direction may warrant more attention than several superficial experiments.

Reserve sufficient budget for at least one full independent confirmation campaign and, where affordable, a second confirmation or integrated strength comparison.

Prioritize the strongest opportunities rather than evenly distributing resources across a checklist.

When a candidate shows promising results:

- Investigate why it improved.
- Assess whether the mechanism is robust.
- Identify complementary improvements.
- Continue developing it where the evidence supports further gains.
- Independently qualify the resulting candidate.

When a candidate fails:

- Determine why.
- Preserve adverse evidence.
- Reconsider implementation cost, activation, parameterization and architectural interactions.
- Pursue a materially changed approach when justified.
- Otherwise move to the next promising research direction.

Do not stop merely because three experiments have failed.

Do not prematurely conclude that the engine has exhausted its improvement opportunities after a small number of narrow tests.

Do not substitute an increasingly elaborate theoretical audit for actual engine development and tournament experimentation.

The substantial available budget is intended to give you room to research deeply, iterate and test candidates properly.

Use it intelligently.

## 11. Computational authorization and budget reallocation

The Stage 4B ceilings are:

- 20 aggregate local CPU-hours.
- 10 benchmark host wall-hours.
- 1,800 charged game starts.

These resources are explicitly reallocated from the unused Stage 3 and Stage 4 allocations.

The conservative recorded debits for those stages were:

- Stage 3: 0.21 CPU-hours, 0.10 host-hours and 120 charged starts.
- Stage 4: 0.571 CPU-hours, 0.339 host-hours and 400 charged starts.

Their original combined ceilings were 24 CPU-hours, 12 host-hours and 2,400 starts.

Verify the actual ledgers and record the reallocation in the roadmap before substantial work.

Do not increase the original overall project ceilings of 58 CPU-hours, 30 benchmark host-hours and 5,712 charged starts.

Do not borrow from Stage 5 or Stage 6.

Preserve the existing conservative accounting conventions, including applicable fixture, replay and recovery charges.

Do not interpret 1,800 charged starts as authorization for 1,800 competitive games if other required charges reduce that capacity.

Prepare an initial resource plan that supports meaningful exploration while reserving adequate capacity for independent confirmation, final integration checks and required regression validation.

Dynamically reallocate resources within Stage 4B as evidence warrants.

These are ceilings, not mandatory expenditure targets. Nevertheless, do not treat minimal computational consumption as a measure of project success.

Reserve enough capacity to investigate promising mechanisms properly.

## 12. Opening allocations and evidence independence

The unconsumed Stage 3 and Stage 4 opening allocations may be reassigned to Stage 4B.

Preserve all consumed-family exclusions.

If more independent development families are necessary, you are authorized to extend the existing opening allocation through the established licensed source, ancestry-aware selection and overlap-audit procedures.

Freeze any new allocations and their intended use before the corresponding experiments.

Keep screening, tuning, confirmation and integrated comparison data appropriately separated.

Do not use Stage 5 allocations without separate authorization.

Keep the entire Stage 6 final schedule sealed and unplayed.

Do not access its decryption key, inspect its plaintext or use final qualification families during Stage 4B.

Maintain independent replay, strict clock enforcement, reproducible binary identities, durable recovery and pair-aware statistical reporting.

## 13. Practical competitive comparison

Use the accepted Stage 4 entry engine as the primary development parent until a stronger candidate independently qualifies.

Also maintain the original v1.0 reference throughout the campaign.

Once credible improvements emerge, evaluate their practical cumulative effect.

Where justified, compare the integrated candidate against:

- The Stage 4B entry engine.
- Original Pandafish v1.0.
- Pandatran.
- Pandamizu.
- A suitably calibrated independent engine.

Prioritize the original v1.0 and accepted development baseline comparisons.

External opponents are useful for detecting narrow self-play overfitting, tactical regressions and style-dependent weaknesses.

Do not infer absolute Elo from a single opponent or a Stockfish skill setting.

Use optional comparisons selectively so they do not consume resources required for the primary strength objective.

## 14. Controlled hardware conditions

Use the qualified Apple Silicon M2 environment established in Stage 2.

Before controlled profiling or competitive testing, verify AC power, Low Power Mode status, competing workloads, host stability and qualified resource settings.

Use the qualified one-slot or two-slot match topology as appropriate.

Do not increase concurrency without bounded validation.

Do not terminate unrelated processes or change system settings yourself.

If background activity temporarily prevents controlled testing, continue research, implementation and safe functional validation where practical.

Notify me when intervention is necessary rather than silently abandoning promising research.

Preserve incremental checkpoints so interruptions do not require repeating completed experiments.

## 15. Correctness and quality requirements

Scientific and engineering rigor remain mandatory.

Do not compromise:

- Legal move generation.
- Repetition and draw correctness.
- Mate and terminal-state semantics.
- Search cancellation.
- UCI protocol correctness.
- Clock safety.
- State ownership and race safety.
- Independent game replay.
- Tournament recovery guarantees.
- Pure-Go production builds.
- Existing platform compatibility.

Run focused checks during experimentation and comprehensive checks before accepting changes.

Maintain both root and nested chess-module validation.

Preserve exact-work parity where claiming an exact-equivalent optimization.

Investigate genuine engine failures rather than concealing or excluding them.

Keep all negative, inconclusive and adverse evidence.

Distinguish speculative hypotheses, development results, exact-work improvements and independently qualified playing-strength gains.

## 16. Stopping conditions

The previous three-failed-hypothesis stopping rule is explicitly suspended for Stage 4B.

Continue autonomously until one of the following applies:

- A substantial competitive improvement has been independently qualified, and further work has materially diminishing expected value.
- The authorized computational budget cannot accommodate another meaningful experiment and the required closing checks.
- Extensive research and competitive experimentation demonstrate that the remaining opportunities lack a reasonable expected return.
- An unresolved material correctness, infrastructure or resource blocker prevents trustworthy continuation.
- The authorized scope has been genuinely exhausted.

A first successful promotion does not automatically require ending the campaign if additional substantial improvements remain plausible and the budget can support them.

Similarly, one or several failed experiments do not establish that further research is unjustified.

Before ending without a meaningful competitive gain, provide a substantive research-exhaustion assessment covering:

- Which major engine weaknesses were investigated.
- Which alternative implementations were attempted.
- Which promising candidates received competitive testing.
- Why borderline candidates were or were not pursued.
- Which architectural constraints prevented progress.
- Whether a deeper architectural modernization would be justified.
- Why the remaining available budget cannot reasonably be used to answer another meaningful question.

Do not use an early stopping justification merely to avoid complex engineering work.

Equally, do not perform pointless experiments just to satisfy an activity quota.

## 17. Preserve later-stage boundaries

Genuine default-disabled UCI pondering remains a mandatory Stage 5 feature.

Preserve the Stage 2 search-session ownership foundations and avoid interfering with the future pondering implementation.

Do not implement the complete pondering feature during Stage 4B.

Do not start live Lichess games, access production Raspberry Pi systems, modify bot configurations, publish a release or proceed to Stage 5 or Stage 6.

Do not perform final holdout qualification.

The purpose of Stage 4B is competitive development and independently supported strength improvement before integration and release preparation.

## 18. Deliverables and owner review

Complete an extensive, evidence-backed competitive development campaign.

Retain only independently qualified playing changes in the accepted production baseline.

Preserve promising but unqualified candidates separately, with clear evidence and instructions for future investigation.

Run comprehensive normal, race and vet checks in both Go modules, pure-Go native and Linux ARM64 builds, independent correctness validation, UCI regression checks and evidence audits.

Freeze the accepted Stage 4B playing baseline and record exact source and binary identities.

Update the roadmap, AGENTS.md and supporting documentation as necessary to accurately reflect the new research procedures and completed work.

Preserve historical documentation mappings, provenance and repository writing conventions.

Prepare a durable Stage 4B handoff covering:

- Extensive comparative research findings.
- Diagnosed engine limitations.
- Research agenda and prioritization.
- All experimental hypotheses and implementations.
- Candidate refinements and combinations.
- Rejected and inconclusive experiments.
- Search and evaluation improvements.
- Performance and resource measurements.
- Competitive match results.
- Pair-aware statistical evidence.
- Independent confirmation results.
- Integrated comparisons.
- Direct competitive evidence against original v1.0.
- Comparisons against other engines where performed.
- Accepted production baseline.
- Remaining experimental candidates.
- Computational budget consumption and remaining resources.
- Opening allocation and consumption records.
- Remaining risks and prioritized Stage 5 starting actions.

Explicitly assess whether the resulting engine represents a meaningful competitive improvement over Pandafish v1.0.

If the campaign succeeds, provide the strongest defensible evidence for the improvement.

If it does not succeed, report that honestly and provide a substantive explanation of what the extensive research revealed. Do not claim that procedural completion alone satisfies the competitive objective.

Commit the authorized changes, push development/v2-stage-4b and open one focused pull request against main.

Provide a concise completion report with the PR link, actual strength outcomes, retained improvements, rejected experiments, verification results, cumulative resource consumption and explicit Stage 4B gate status.

Do not merge the pull request.

Do not begin Stage 5.

Stop at the Stage 4B owner review gate.

## Final direction

Be ambitious, creative, scientifically rigorous and autonomous.

Do not be excessively conservative about exploring plausible improvements. Use the testing infrastructure we built.

Give promising candidates the research, implementation effort, refinement and competitive testing they deserve.

The objective is not to produce another impressive collection of research documentation with an unchanged playing engine.

The objective is to substantially improve Pandafish while preserving its identity as an entirely Go-native chess engine.

Make a serious, sustained effort to accomplish that objective.

#GOCOOKING

# Pandafish v2.0 — Stage 5: Integrated Strength Development, Genuine Pondering and Release Candidate Qualification

Begin Stage 5 of the Pandafish v2.0 development project.

This is a fresh Codex context using GPT-6.2-Sol at High reasoning effort.

I explicitly authorize autonomous research, implementation, competitive experimentation, targeted additional strength development, genuine UCI pondering implementation, integration testing, local computation, documentation updates, commits, pushing the dedicated branch and opening the Stage 5 pull request.

## 1. Context and objectives

Stage 4B successfully achieved a substantial competitive improvement through ambitious, evidence-driven research and coordinated search and evaluation development.

The independently qualified H5 engine achieved:

- 78.39% over 192 games against original Pandafish v1.0 at 10+0.1, with a paired 95% interval of 72.92%–83.59%.
- 80.47% over 256 games against the Stage 4 entry engine at 10+0.1, with a paired 95% interval of 75.59%–85.16%.

The accepted H5 engine combines search-local quiet cutoff history, guarded late-move reductions and contextual tapered evaluation.

Stage 5 has three primary objectives:

1. Implement and independently qualify genuine, default-disabled UCI pondering.
2. Pursue additional meaningful competitive strength improvements where justified by research and experimental evidence.
3. Integrate, validate and freeze the exact Pandafish v2.0 release candidate for Stage 6.

We no longer need to rescue the fundamental competitive objective. Stage 4B accomplished it.

However, we should not prematurely abandon promising opportunities to make Pandafish even stronger.

Maintain the ambitious, creative and empirical research approach that succeeded in Stage 4B while protecting the qualified H5 baseline and mandatory release requirements.

## 2. Establish repository context

Verify that PR #48 has been merged and that current main contains the accepted Stage 4B implementation and evidence.

Read:

- AGENTS.md
- PANDAFISH_V2_ROADMAP.md
- PROMPTS.md
- docs/RESEARCH_CHECKPOINT.md
- docs/STAGE_2.md
- docs/STAGE_3.md
- docs/STAGE_4.md
- docs/STAGE_4B.md
- docs/ENGINE.md
- docs/REPOSITORY_AUDIT_V2.md
- Relevant benchmark, research, evidence and release documentation.
- The complete Stage 4B experiment register and relevant candidate decisions.

Create development/v2-stage-5 from verified merged main.

Record this exact authorization in the existing prompt ledger.

Freeze and reproduce the accepted H5 engine, qualified tournament runner and original Pandafish v1.0 reference.

The Stage 4B qualified playing source is:

4257dbbc06f85cd9400d5f6f151f85f1c12f5633

The tested Darwin ARM64 executable SHA-256 is:

81b8495fd5a31a3bd70606bbe8a8171e2002a61318cbb3313e8c40ecda99019b

Verify these identities against the accepted repository state and handoff.

Do not assume that the current checkout, an experimental branch or an unverified executable represents the qualified baseline.

Preserve the exact H5 baseline throughout Stage 5 so unsuccessful additional work can be rejected without jeopardizing the demonstrated competitive gains.

## 3. Preserve Pandafish's identity and engineering standards

Pandafish must remain an entirely Go-native chess engine.

All first-party engine, tooling, testing, benchmarking, diagnostic and research source must remain Go.

Production builds must use CGO_ENABLED=0.

Preserve the custom Go tournament runner, research infrastructure and existing chess backend.

Pinned external executables and the actual external lichess-bot client remain permitted for independent development validation.

Preserve existing supported standard-chess functionality and all six macOS, Linux and Windows distribution targets across AMD64 and ARM64.

Do not introduce NNUE, Chess960, parallel search, personality development or unrelated features.

Reuse existing tools rather than creating duplicate research infrastructure.

Delegate deterministic execution, measurement, calculations, statistical analysis and evidence processing to Go.

Reserve model reasoning for engineering, diagnosis, research prioritization and interpretation.

## 4. Plan and prioritize mandatory work

Before substantial implementation or experimentation, establish a Stage 5 execution plan covering:

- Genuine pondering implementation and qualification.
- Additional targeted strength research.
- Ordinary-search regression protection.
- Integrated prequalification.
- Release candidate freezing.
- Computational accounting and opening-family allocations.
- Required closing validation.

Prioritize mandatory pondering and integration requirements over optional strength development.

Reserve sufficient resources for all mandatory work before launching optional competitive experiments.

At minimum, preserve the roadmap's dedicated pondering and clock-validation reserve of 3 CPU-hours, 2 benchmark host-hours and 64 charged starts.

Increase the internal reservation if the actual feature-validation plan requires more capacity, including fixtures, replay and recovery.

Also reserve the resources and independent opening families necessary for integrated prequalification and final regression checks.

Pondering and additional playing-strength development must remain separately attributable.

You may organize their implementation order according to engineering dependencies and experimental efficiency, but do not allow optional strength research to leave mandatory feature qualification incomplete.

## 5. Implement genuine UCI pondering

Follow the complete pondering specification in docs/ENGINE.md, the Stage 2 search-session ownership foundations and relevant Stage 4B engine architecture.

Review the UCI protocol, actual external lichess-bot behavior and Pandamizu's successful pondering implementation and qualification evidence.

Pandafish must implement genuine pondering, not a simulated wait, repeated search or fresh timed search after ponderhit.

### Public UCI interface

Advertise:

option name Ponder type check default false

Accept the setting without initiating unsolicited speculative work.

Pondering must remain disabled by default in ordinary client usage.

Support explicit go ponder commands according to the documented UCI behavior, including protocol-capable callers that send them without setting the option.

Provide legal predicted opponent replies through:

bestmove MOVE ponder REPLY

Only include a ponder reply when a valid continuation is available from a completed search result.

Validate the predicted reply against the resulting position and relevant game history.

Do not manufacture a prediction from an incomplete iteration, unrelated transposition-table bound or illegal continuation.

### Genuine search behavior

A ponder search must perform actual iterative search on the supplied predicted position before ponderhit.

On ponderhit:

- Continue the same search generation.
- Preserve valid search work already performed.
- Preserve completed iterations, accumulated nodes and search state.
- Preserve applicable root ordering and transposition-table information.
- Transition the existing worker to ordinary clock management without restarting the search.
- Charge ordinary engine time only from receipt of ponderhit.
- Respect the supplied clock and increment.
- Return a previously completed legal result promptly when the post-hit budget does not permit further work.

A warm transposition table following a restarted worker does not constitute genuine pondering.

Prove work preservation and generation continuity using deterministic instrumentation and direct test evidence.

If a ponder search reaches its work or depth limit before ponderhit, retain the completed result and park efficiently without prematurely publishing bestmove or busy polling.

Maintain a single search worker and the existing controller ownership model.

### Lifecycle and cancellation

Implement correct handling of:

- Immediate ponderhit.
- Ponderhit during an active iteration.
- Ponderhit after the worker has parked.
- Stop before ponderhit.
- Stop after ponderhit.
- Incorrect predicted moves.
- Position replacement.
- Replacement go commands.
- ucinewgame.
- Repeated or stray ponderhit and stop commands.
- isready during active searching.
- Quit and EOF.
- Terminal positions.
- Restricted-root searches.
- Special-move predictions.
- Rapid command sequences and cancellation races.

Maintain exclusive ownership of mutable search state.

Prevent premature, duplicate or stale bestmove output.

On an explicit stop, publish exactly one applicable legal result according to the documented lifecycle.

On superseding commands and teardown, preserve the existing silent-cancellation semantics where specified.

Join terminated workers before reusing shared mutable caches.

Verify responsive cancellation and clean shutdown.

Preserve the existing ordinary-search behavior when pondering is disabled.

## 6. Independently qualify pondering

Pondering is a mandatory feature gate, separate from competitive strength qualification.

Implement a comprehensive Go-native qualification matrix using controlled clocks, deterministic fixtures, subprocess tests, seeded randomized command sequences and real-clock validation.

Follow the detailed test requirements in docs/ENGINE.md.

Verify:

- Genuine search work before ponderhit.
- Preservation of completed work across ponderhit.
- Continued search within the same generation where time permits.
- No pre-hit ordinary-clock charge.
- Correct handling of completed and parked results.
- Legal predicted opponent replies.
- Correct hit and miss behavior.
- Exactly-once result publication.
- No stale output after position replacement.
- Responsive protocol handling.
- Race safety.
- Bounded memory and goroutine behavior.
- Efficient parked-worker CPU consumption.
- Prompt cancellation and shutdown.
- Ordinary-search parity.

Target the documented 1,000 seeded randomized command sequences and applicable unloaded and defined-contention latency thresholds.

Report worst-case latency as well as percentiles.

Test the controlled-clock 0–10 ms boundary cases on both colors, with and without increment.

Perform native M2 real-clock checks at practical and qualified low-clock settings.

Carry forward the Stage 2 findings that the 80 ms + 5 ms stress profile produced genuine flags and remained outside the qualified profiles.

Diagnose the underlying risks and establish explicitly qualified practical-clock boundaries.

Do not assume that a synthetic boundary test establishes real operating-system scheduling guarantees at arbitrarily small time controls.

Genuine flags in a required safety lane must be investigated rather than ignored.

Perform practical 3+2 validation with pondering enabled and disabled.

Measure idle, active-search, parked and defined shared-host behavior.

Use both normal and race-enabled validation in the appropriate Go modules.

## 7. Qualify actual lichess-bot integration

Use the pinned actual external lichess-bot client and its relevant dependency identities, following the repository's pondering qualification plan.

The purpose is to verify compatibility with real client behavior, not merely a simplified imitation of the UCI protocol.

Use offline, disposable, credential-free fixtures.

Verify:

- The first-turn no-ponder exception.
- Normal bestmove output with a legal predicted reply.
- Subsequent genuine go ponder behavior.
- Correct predicted-move hits.
- Incorrect-prediction stop and drain behavior.
- Correct actual-position replacement after a miss.
- Clock propagation.
- Reconnect and teardown behavior.
- Default-disabled pondering controls.

Preserve relevant wire transcripts and independent legality evidence.

Keep first-party fixture and orchestration source Go. Executing the actual pinned external client as a validation subject is permitted.

Do not access real API tokens, modify production configurations, connect to live Lichess games or change deployed bots.

If the actual wrapper cannot be independently qualified, identify the blocker explicitly rather than treating a simplified protocol fixture as equivalent.

## 8. Pursue additional high-value competitive research

Stage 4B demonstrated the value of coordinated engineering, substantive hypotheses and actual competitive testing.

Apply the same philosophy to the remaining high-value research opportunities, within Stage 5's more focused integration and release-candidate scope.

Review the Stage 4B handoff, adverse game evidence, profiles and experimental candidates.

The leading remaining opportunities include:

### Guarded null-move pruning

The H4 experiment achieved 58.59% in its development comparison on H1.

This is promising but does not establish a marginal benefit on the qualified H5 engine.

Investigate guarded null-move pruning directly on H5.

Study whether the mechanism activates sufficiently at relevant search depths and practical time controls.

Protect zugzwang positions, repetition semantics, mate bounds, en passant state, transposition-table semantics and required verification behavior.

Use an appropriate time control that meaningfully exercises the mechanism.

Allow a coherent implementation or materially justified refinement rather than blindly transferring the experimental H4 patch.

### Root search and transposition-table utilization

The H3 combined root-scout and deeper-TT-reuse trial was inconclusive.

Determine whether a root-only scout ablation, a different TT policy or another well-supported mechanism offers a meaningful benefit.

Do not repeat the unchanged inconclusive package.

### Endgame conversion and contextual evaluation

Stage 4B identified adverse rook-ending and conversion examples.

Investigate whether these reflect evaluation scaling, insufficient search, time allocation, positional understanding or another identifiable weakness.

Consider a focused correction or coherent improvement where evidence supports it.

Avoid speculative broad retuning of the already successful H5 evaluator.

### Go-native exact-work efficiency

H6 preserved exact work and achieved a 4.57% median timing improvement, below its preregistered 5% gate.

Preserve that historical decision.

A materially improved implementation or justified optimization package may be investigated prospectively.

Do not simply lower the previous threshold and retrospectively declare H6 successful.

### Independent opportunities

You may identify higher-value mechanisms through current profiling, comparative source research, game analysis or new findings.

These directions are research leads, not a mandatory implementation checklist.

Prioritize actual expected strength benefit and meaningful experimental evidence.

## 9. Conduct ambitious but focused experiments

Use the successful Stage 4B methodology where applicable:

- Evidence-driven comparative research.
- Coherent experimental hypotheses.
- Meaningful activation and cost measurements.
- Development-only diagnostics.
- Competitive screening.
- Prospectively defined follow-up tests.
- Justified refinements and ablations.
- Integrated experimental candidates.
- Independent qualification.

Do not return to the excessively conservative pattern of rejecting plausible mechanisms based solely on narrow surrogate measurements.

Give promising candidates sufficient implementation effort and competitive testing to establish their actual practical value.

Do not require every small component of a coherent improvement to independently demonstrate statistically significant Elo gains before testing the package.

However, Stage 5 is not another unrestricted architectural research campaign.

Concentrate on the highest-value remaining opportunities that can be investigated without compromising mandatory pondering, integration and release-candidate qualification.

A reasonable plan is two to four substantive additional strength hypotheses or focused experimental packages, subject to actual evidence and reserved resources.

This is a planning expectation, not a quota.

The default roadmap stopping rule concerning three consecutive unsuccessful strength hypotheses remains applicable in Stage 5.

Do not continue simply to consume remaining compute.

Equally, do not stop after one narrow experiment when another clearly promising investigation fits the remaining budget.

An unchanged H5 playing baseline is a perfectly acceptable strength outcome for Stage 5 because Stage 4B already established a substantial improvement.

## 10. Competitive methodology and promotion

Use the qualified Go tournament runner and approved host profiles.

Maintain the statistical discipline that supported Stage 4B's successful independent qualification.

You may prospectively apply the validated Stage 4B exploratory methodology, including coherent packages and appropriately designed follow-up tests, where compatible with Stage 5 scope.

Record the applicable decision protocol before launching experiments.

Use:

- Fresh development opening families.
- Reversed-color pairs.
- Strict increment clocks.
- Independent replay.
- Frozen binary identities.
- Durable recovery.
- Pair-aware statistical reporting.
- Appropriate multiplicity handling.

Keep pondering disabled in all primary competitive strength-development and qualification matches.

Compare new playing-strength candidates directly against H5 or a subsequently independently qualified immediate parent.

Do not rely solely on comparisons against weaker historical Pandafish versions to demonstrate a new marginal gain.

Retain production playing-strength changes only after independent qualification satisfying the existing observed score of at least 55% and paired 95% lower score bound above 50% requirements.

Promising smaller effects may remain in clearly experimental branches, but must not enter the frozen production baseline without appropriate independent qualification.

Reserve sufficient capacity for an independent integrated comparison where multiple changes are combined.

Do not combine unrelated exploratory scores, reuse consumed confirmation families, retrospectively alter gates or repeatedly test until favorable results appear.

Keep exact-work performance claims distinct from measured strength gains.

## 11. Computational authorization

The authorized Stage 5 ceilings are:

- 16 aggregate local CPU-hours.
- 8 benchmark host wall-hours.
- 1,600 charged starts.

These are maximums, not mandatory expenditure targets.

Verify cumulative project accounting and all previously recorded debits.

Preserve the original overall project ceilings of 58 CPU-hours, 30 benchmark host-hours and 5,712 charged starts.

Do not automatically carry forward unused Stage 4B allocations.

Do not borrow from Stage 6.

Preserve the entire Stage 6 qualification reserve.

Maintain the existing conservative accounting conventions, including competitive launches, independent replays, applicable fixtures, superseded launches and recovery attempts.

Recognize that the charged-start ceiling may become the binding constraint well before CPU or host-time capacity is exhausted.

Before beginning optional competitive research, calculate the remaining capacity after reserving:

- Mandatory pondering qualification.
- Practical clock and client validation.
- Integrated competitive prequalification.
- Independent strength confirmation where warranted.
- Comprehensive closing verification.
- Reasonable recovery headroom.

Do not launch experiments that cannot fit together with the mandatory closing work.

Persist incremental checkpoints and cumulative resource accounting.

Context interruptions, host interruptions and usage-limit interruptions must not reset completed work or computational budgets.

## 12. Opening-family allocation

Preserve all previously consumed opening-family exclusions.

Use the existing Stage 5 development-only allocations for their designated integrated and optional transfer purposes.

If additional fresh development or confirmation families are required for authorized Stage 5 strength research, you may extend the licensed opening allocation through the established ancestry-aware selection, provenance and overlap-audit procedures.

Reserve the existing integrated prequalification cohort independently of candidate selection.

Ensure any new allocations exclude all historically consumed and reserved families, including the sealed Stage 6 families.

Do not access the Stage 6 decryption key or inspect the final schedule to accomplish this.

Use existing non-revealing allocation records or an appropriately isolated owner-controlled overlap verification procedure. If independence cannot be demonstrated without exposing the holdout, report the blocker before using the new allocation.

Keep all 192 Stage 6 final families sealed and unplayed.

Verify that the original ciphertext commitment remains unchanged.

## 13. Optional Pandatran and Pandamizu comparisons

I am interested in understanding where the new Pandafish stands relative to my other chess engines.

Where resources and fresh independent opening families permit, conduct descriptive direct comparisons against:

- Pandatran v1.0.
- Pandamizu v1.0.

Use pinned source and binary identities and fair, documented configurations.

Prefer the qualified 10+0.1 profile, equal time, one search worker per engine and pondering disabled.

Use comparable memory settings where supported and disclose any necessary differences.

Do not treat historical comparisons through original Pandafish v1.0 as equivalent to direct head-to-head results.

Report actual W/D/L, score, paired interval and relative Elo estimate where appropriate.

These comparisons are optional research milestones, not release gates.

Prioritize mandatory pondering, independently qualified marginal improvements, integrated prequalification and release-candidate verification ahead of optional external matches.

Do not sacrifice required work or the Stage 6 reserve to obtain these comparisons.

## 14. Controlled hardware conditions

Use the qualified Apple Silicon M2 environment.

Before controlled performance measurements and competitive matches, verify:

- AC power.
- Low Power Mode disabled.
- No competing heavy workloads.
- Qualified concurrency and resource settings.
- Stable host conditions.

Monitor material macOS background activity according to the existing measurement and recovery procedures.

Do not terminate unrelated processes or change system settings yourself.

If a host interruption occurs, preserve valid completed pairs, charge superseded attempts and resume the original frozen manifests when appropriate.

Do not restart an entire valid sample unnecessarily.

Continue safe functional implementation and research when controlled measurement is temporarily unavailable.

Notify me when intervention is necessary.

Distinguish deliberately introduced, defined contention for feature-safety testing from uncontrolled background load during competitive benchmarking.

## 15. Integrated prequalification

After selecting the final accepted playing-strength configuration and completing genuine pondering, integrate the complete production engine.

Validate all interactions between search, evaluation, clock management, worker ownership, predicted replies and ordinary UCI behavior.

Verify that adding pondering does not unintentionally alter ordinary-search decisions, search work or performance beyond documented and justified changes.

Where exact-work parity is expected, demonstrate it directly.

Where playing behavior intentionally changes, qualify the change using the appropriate independent evidence.

Run the roadmap's integrated development-only prequalification comparison directly against original Pandafish v1.0.

Use fresh independent families reserved before candidate selection and the qualified competitive profile.

Keep pondering disabled for this comparison.

The purpose is to establish credible evidence that the final integrated candidate retains the substantial Stage 4B improvement and warrants spending the final Stage 6 reserve.

Predeclare the integrated comparison's sample, interpretation and advancement criteria.

Do not confuse the smaller integrated prequalification with the independent final release qualification.

Investigate material regression signals.

If optional additional strength changes fail, return to the independently qualified H5 playing baseline rather than jeopardizing v2.0.

If the pondering implementation introduces an unresolved ordinary-search regression, correct it or report a blocked feature gate.

Reassess the Stage 6 campaign feasibility using the actual integrated candidate, expected game duration, measured resource behavior and recovery headroom.

Explicitly reconcile the Stage 6 launch and recovery reservation with the conservative charged-start accounting, including independent replay and required runtime fixtures.

Do not assume that 384 competitive games consume only 384 charged starts.

Keep the approved Stage 6 sample and statistical gate unchanged.

## 16. Freeze the v2.0 release candidate

Once all mandatory Stage 5 requirements are satisfied, freeze the exact production release candidate.

Record:

- Exact source commit and tree identity.
- Chess-backend identity.
- Native executable SHA-256.
- Linux ARM64 cross-build identity.
- Qualified tournament runner identity.
- Go toolchain and reproducible build commands.
- Accepted search and evaluation mechanisms.
- Final UCI options and defaults.
- Pondering behavior and qualification status.
- Relevant resource configuration.
- Integrated competitive evidence.
- Remaining known limitations.

Ensure pondering remains disabled by default.

The frozen candidate must be suitable for Stage 6 final independent qualification.

Do not introduce unqualified experimental mechanisms into the candidate.

Do not modify the frozen playing source after its qualification without explicitly recording a new candidate and repeating applicable checks.

Do not publish or tag the final release during this stage.

## 17. Comprehensive validation

Run applicable verification in both Go modules:

- Normal tests.
- Race tests.
- Vet checks.
- Pure-Go native builds.
- Linux ARM64 pure-Go cross-builds.
- Independent legality and rules validation.
- Repetition and terminal-state checks.
- UCI regression.
- Search-session lifecycle checks.
- Genuine pondering qualification.
- Offline real-client integration.
- Clock safety and cancellation.
- Independent game replay.
- Tournament recovery.
- Evidence and provenance audits.

Preserve all historical evidence and documentation mappings.

Do not silently regenerate historical labels using a changed evaluator.

Preserve rejected candidates and adverse cases.

Clearly distinguish:

- Independently qualified playing-strength gains.
- Experimental or inconclusive improvements.
- Exact-work efficiency changes.
- Correctness fixes.
- Pondering feature qualification.
- Cross-build coverage.
- Native runtime coverage.

Do not claim Raspberry Pi native qualification based solely on an ARM64 cross-build.

## 18. Prepare the Stage 6 handoff

Prepare a compact but complete durable handoff containing:

- Stage 5 entry H5 baseline identity.
- Final accepted release candidate identity.
- Additional strength research and outcomes.
- Rejected and inconclusive candidates.
- Independent marginal strength results.
- Integrated prequalification against original v1.0.
- Optional direct Pandatran and Pandamizu comparisons.
- Pondering implementation details.
- Proof of genuine work-preserving ponderhit.
- Predicted-reply validation.
- Lifecycle and race-safety results.
- Practical clock and resource measurements.
- Actual credential-free lichess-bot qualification.
- Computational accounting.
- Opening allocation and consumption records.
- Stage 6 campaign feasibility.
- Required final qualification commands and procedures.
- Pending native platform or deployment requirements.
- Remaining risks and limitations.

Verify the Stage 6 encrypted schedule commitment and preserve the owner-controlled key without accessing or exposing it.

The Stage 6 handoff must allow a fresh context to execute the final qualification campaign without reconstructing previous research or repeating completed development work.

## 19. Preserve stage boundaries

Do not:

- Unseal or play the Stage 6 final schedule.
- Perform final held-out release qualification.
- Start live Lichess games.
- Access production Raspberry Pi systems.
- Modify deployed bot configurations.
- Publish distribution artifacts or a release.
- Tag v2.0.
- Begin Stage 6.
- Merge the Stage 5 pull request.

These require separate owner authorization.

## 20. Completion and owner review

Complete the Stage 5 gate defined by the approved roadmap.

Stage 5 is successful when:

- Genuine default-disabled pondering is implemented and independently qualified.
- Ordinary-search correctness and practical behavior are qualified.
- Any retained additional playing-strength improvements are independently supported.
- The integrated candidate demonstrates credible competitive improvement over original v1.0.
- All mandatory verification passes.
- The exact release candidate is frozen.
- Stage 6 remains feasible within its protected reserve.
- The final holdout remains sealed and unplayed.

An unchanged H5 playing baseline with successful pondering integration and prequalification is acceptable.

A further independently qualified strength improvement is highly desirable, but must not come at the expense of mandatory feature or release readiness.

If required gates remain unresolved, report the stage as blocked or incomplete.

Update AGENTS.md, the roadmap, research documentation, experiment records and checkpoint as necessary.

Commit the authorized changes, push development/v2-stage-5 and open one focused pull request against main.

Provide a concise completion report containing:

- PR link.
- Pondering qualification status.
- Additional competitive research results.
- Accepted playing-strength changes.
- Integrated prequalification results.
- Optional other-engine comparisons.
- Exact release candidate identity.
- Verification results.
- Stage and cumulative project resource consumption.
- Remaining limitations.
- Explicit Stage 5 gate status.

Do not merge the pull request.

Do not begin Stage 6.

Stop at the Stage 5 owner review gate.

## Final direction

Stage 4B demonstrated that ambitious research, coordinated engineering and substantial competitive experimentation can produce excellent results in Pandafish.

Carry that philosophy forward.

Give genuinely promising remaining candidates the research and competitive testing they deserve.

Implement pondering properly, with real search continuity rather than a superficial protocol implementation.

Protect the substantial strength gains already achieved.

The objective is to finish Stage 5 with the strongest responsibly qualified, reliable and complete Pandafish v2.0 release candidate that can be produced within the authorized resources.

Be ambitious where the evidence supports it and disciplined where release readiness requires it.

#GOCOOKING

<!-- Stage 6 starting commit a5f284a916ccaeef4d48c2fdb815bf398cb56a60 -->

# Pandafish v2.0 — Stage 6: Final Independent Qualification, Distribution Packaging and Release Review

Begin Stage 6, the final development and qualification stage of the Pandafish v2.0 project.

This is a fresh Codex context using GPT-6.2-Sol at High reasoning effort.

I explicitly authorize final independent competitive qualification, controlled access to the sealed Stage 6 opening schedule under the conditions below, local computation, runtime and integration testing, distribution packaging, release documentation, commits, pushing the dedicated branch and opening the Stage 6 pull request.

I do not authorize release tagging, GitHub release publication, live deployment or subsequent engine development.

## 1. Project context and final objective

Pandafish v2.0 has completed its research, infrastructure, competitive development and feature-integration stages.

Stage 4B established a substantial independent competitive improvement:

- 78.39% over 192 games against original Pandafish v1.0 at 10+0.1, with a paired 95% interval of 72.92%–83.59%.
- 80.47% over 256 games against the Stage 4 entry engine, with a paired 95% interval of 75.59%–85.16%.

Stage 5 successfully implemented and independently qualified genuine default-disabled UCI pondering.

The integrated release candidate retained the qualified H5 playing policy and scored 80.47% over 64 fresh games against original Pandafish v1.0, with a paired 95% interval of 71.09%–89.06%.

The actual offline lichess-bot integration demonstrated genuine search continuity across ponderhit.

Stage 6 is not another competitive development campaign.

Its objectives are:

1. Independently qualify the exact frozen release candidate against original Pandafish v1.0 using the previously sealed final opening schedule.
2. Complete final correctness, reliability, clock, pondering, resource and runtime qualification.
3. Prepare reproducible Pandafish v2.0 distribution packages for all six supported platforms.
4. Prepare accurate release documentation, checksums, build provenance and a durable publication handoff.
5. Submit the completed release for owner review.

Do not pursue additional speculative search, evaluation or performance improvements.

Protect the substantial competitive gains and qualified functionality already established.

## 2. Establish repository context

Verify that PR #49 has been merged and that current remote main contains the accepted Stage 5 implementation, release candidate and qualification evidence.

Read:

- AGENTS.md
- PANDAFISH_V2_ROADMAP.md
- PROMPTS.md
- RELEASING.md
- README.md
- docs/RESEARCH_CHECKPOINT.md
- docs/STAGE_2.md
- docs/STAGE_3.md
- docs/STAGE_4.md
- docs/STAGE_4B.md
- docs/STAGE_5.md
- docs/ENGINE.md
- Relevant benchmark, evidence, research and distribution documentation.

Pay particular attention to:

- tools/research/validation/v2-stage-5/CANDIDATE.md
- tools/research/validation/v2-stage-5/RUNBOOK.md
- tools/research/validation/v2-stage-5/PONDER.md
- tools/research/validation/v2-stage-5/stage6-forecast.json
- The original Stage 2 opening allocation and encrypted final schedule commitment.
- The approved final statistical qualification protocol.

Treat the accepted roadmap, Stage 5 handoff, candidate identity and Stage 6 runbook as authoritative.

Create development/v2-stage-6 from verified merged main.

Record the exact starting commit and this prompt in the existing prompt ledger.

Reuse the established tooling, validation procedures and evidence infrastructure. Do not reconstruct completed research or unnecessarily repeat historical experiments.

## 3. Freeze and reproduce the exact release candidate

The authorized frozen playing commit is:

f316477032f50615a445d3f40203fe8b895ebc07

The frozen source tree is:

a732e30e42d0a84b366e8bdb8e8e7a993df43fb9

The incorporated chess backend tree is:

193413bc24472ec97184d05c49efa98117f7dc6b

The expected Darwin ARM64 executable SHA-256 is:

20b950cb52a12376799162af1b05242a597d47c69f2cd91304166fa1a068932b

The expected Linux ARM64 executable SHA-256 is:

07e36c3fe255b4c1c36704799967da72cafccc39db2486bc864e00c3d5ed521b

The qualified native tournament runner SHA-256 is:

4b873764d1536963031fc17094fb2afd57c044aacf455d1f1a56e8e1556b4853

The original Pandafish v1.0 source commit is:

27a34937c2aaee23d6e22bf60cee9b0075c16ad6

The original v1.0 native executable SHA-256 is:

085346c77e8d4e0040a9002e4182714a9ff3cab950b6ed4e88b654ffa01624e3

Verify these identities against the accepted Stage 5 handoff and actual repository state.

Use the pinned Go 1.25.0 toolchain and established CGO-disabled reproducible build flags.

Reproduce the frozen candidate, original reference and qualified runner from their exact source identities.

Retain separate immutable executables and source exports.

Confirm that the reviewed Stage 5 checkout preserves the frozen production playing source while including its accepted tests and evidence.

Verify candidate UCI identity and settings before final qualification.

The candidate advertises Pandafish v2.0-rc1, uses one search worker and defaults to Ponder=false.

Do not modify its playing source before or during the final strength campaign.

A binary identity mismatch, unexplained source discrepancy or material configuration difference blocks final dispatch until resolved.

## 4. Preserve Pandafish's Go-native identity

Pandafish must remain an entirely Go-native chess engine.

All first-party engine, tooling, testing, benchmarking, research and fixture source must remain Go.

Production builds must use CGO_ENABLED=0.

Preserve the established custom Go tournament runner, research tools, chess backend and evidence infrastructure.

Pinned external executables and the actual pinned external lichess-bot client remain permitted for independent development validation.

Do not introduce foreign-language first-party source, embedded scripts, production dependencies on other chess engines or unnecessary replacement tooling.

Use the existing Go tooling for deterministic execution, calculations, measurement, statistical aggregation, evidence processing and packaging where practical.

Follow AGENTS.md and preserve the repository's existing engineering and documentation conventions.

## 5. Computational authorization and protected reserves

The authorized Stage 6 ceilings are:

- 12 aggregate local CPU-hours.
- 6 benchmark host wall-hours.
- 1,200 charged starts.

The cumulative project debit through Stage 5 is:

- 10.643 aggregate CPU-hours.
- 6.162 benchmark host-hours.
- 3,658 charged starts.

Verify these values against the actual accepted ledgers.

Preserve the original overall project ceilings of:

- 58 aggregate CPU-hours.
- 30 benchmark host-hours.
- 5,712 charged starts.

The Stage 6 primary campaign reservation is:

- Up to 9 aggregate CPU-hours.
- Up to 4.5 benchmark host-hours.
- Up to 960 charged starts.

The campaign's charged-start allocation comprises:

- 384 primary competitive launches.
- 384 independent replays.
- Up to 96 replacement launches.
- A conservative allowance of up to 96 corresponding replacement replays.

Preserve the remaining mandatory runtime and integration reservation of:

- 3 aggregate CPU-hours.
- 1.5 benchmark host-hours.
- 240 charged starts.

Verify the integrated candidate's forecast and actual host readiness before dispatch.

The accepted Stage 5 forecast projects approximately 2.75 occupied host-hours and 5.17 aggregate CPU-hours for the campaign, including recovery.

These are planning estimates, not guaranteed consumption.

Preserve sufficient capacity for closing validation, release identity verification, recovery, evidence processing and required runtime checks.

Account for all applicable fixture starts, independent replay, aborted attempts, superseded launches, recovery and substantial computational validation.

Do not silently expand the authorized ceilings or use unassigned resources from earlier stages.

Do not consume resources merely because they remain available.

## 6. Controlled hardware preflight

Use the qualified Apple Silicon M2 benchmark environment established during the earlier stages.

Before the final campaign, verify:

- The Mac is connected to AC power.
- Low Power Mode is disabled.
- No competing chess workloads are active.
- Background macOS activity does not materially compromise controlled measurements.
- The qualified two-slot match topology is available.
- Engine and runner identities match their frozen digests.
- Sufficient disk space, memory and computational capacity are available.
- The host can remain awake throughout controlled execution.

Follow the existing host qualification and recovery procedures.

Do not terminate unrelated processes or alter system settings yourself.

If Spotlight, media analysis or another material background workload interferes, preserve valid evidence and follow the established interruption procedure.

Notify me if intervention is required.

Use caffeinate as appropriate to prevent idle sleep during the authorized local qualification.

Do not treat deliberately defined contention for runtime-safety testing as equivalent to uncontrolled competing workloads during the primary competitive campaign.

## 7. Freeze the final protocol before unsealing the holdout

The Stage 6 opening schedule was independently allocated and sealed during Stage 2.

All 192 final opening families remain unplayed.

The expected encrypted schedule SHA-256 is:

586da557c45c548d95638102dc5519efbe8f1a63625199872bcf2f8c2eb6c9f1

The expected plaintext commitment is:

4cf0e7bf668be4d7be3d2c922591744d383a51cc5caea2a04eefd9b05e81c697

The owner-local decryption key was preserved outside Git at:

tmp/v2-stage-2/final-opening-key

Verify these identities and paths against the accepted Stage 2 and Stage 5 records.

Before accessing the plaintext schedule:

- Verify the exact frozen candidate.
- Verify the original v1.0 reference.
- Verify the qualified runner.
- Verify host readiness.
- Freeze the complete match protocol.
- Freeze the statistical decision rule.
- Freeze resource limits and recovery procedures.
- Verify the ciphertext commitment.
- Record the complete pre-dispatch plan.

This prompt explicitly authorizes controlled local use of the existing decryption key once those conditions are satisfied.

Do not print, expose, commit, upload or unnecessarily duplicate the key.

Use the existing authenticated decryption procedure and verify the resulting plaintext against its original commitment.

Do not modify, filter, replace or selectively sample from the sealed final schedule.

Do not reveal or use the opening families for tuning, candidate selection or any additional development purpose.

The entire final schedule is dedicated to one prespecified independent qualification decision.

If the key is missing, authentication fails or the plaintext commitment cannot be verified, report the blocker. Do not silently substitute a newly generated schedule.

## 8. Execute the definitive independent strength comparison

Run the exact final qualification campaign established by the roadmap and Stage 5 runbook.

The primary comparison is:

- Candidate: frozen Pandafish v2.0-rc1.
- Reference: original published Pandafish v1.0.
- Opening families: all 192 sealed families.
- Games: 384.
- Both colors played from each identical opening history.
- Time control: 10 seconds plus 0.1 seconds increment per move.
- One search worker per engine.
- GOMAXPROCS=1 for the engine processes.
- Pondering disabled.
- Fresh engine processes per game.
- Strict increment clock enforcement.
- No competitive timing grace.
- No opening books or tablebase assistance.
- Qualified two-slot M2 topology.
- Frozen engine, runner and schedule identities.

Partition the original final schedule into two balanced 96-family shards according to the established procedure.

Freeze both manifests before launching.

Use the exact qualified runner and Stage 5 runbook commands, including the approved watchdog, CPU, wall, RSS and start limits.

Do not introduce a different tournament runner or modify the frozen runner's behavior.

Preserve full reproducibility, including exact commands, host description, source identities, binary hashes, schedule commitments and manifests.

Require completion of the full prespecified sample.

Do not stop early because the candidate appears to be winning decisively.

Do not extend the sample because the result is weaker than expected.

Do not inspect interim results for the purpose of modifying the candidate, altering the schedule or changing the qualification decision.

Operational monitoring for faults, progress, clock safety, resource limits and host interruption remains permitted.

## 9. Recovery and independent replay

Follow the existing durable recovery procedure.

If the host experiences a verified infrastructure interruption:

- Preserve all valid completed pairs.
- Preserve original manifests and journals.
- Preserve genuine engine faults and their scored outcomes.
- Account for superseded and replacement starts.
- Resume only the affected work according to the approved runner semantics.
- Do not replace genuine engine failures with fresh favorable results.
- Do not reset the computational ledger.

Do not restart a completed sample simply because its outcome is undesirable.

Independently replay every counted primary game using the pinned Stockfish oracle and qualified increment-audit procedure.

The pinned Stockfish executable SHA-256 is:

dc2f18c34ae962dff591b66147d220ec06e61d756b93d8a4f5e04fd8e55c251f

Verify legal moves, terminal outcomes, game history, repetition semantics, clock arithmetic, recorded results, pair completeness and applicable reliability conditions.

Audit both shards independently.

Preserve PGNs, compact game records, raw response evidence, recovery records and the original attempt identities.

Require complete and auditable primary evidence.

Unexplained missing games, unresolved clock discrepancies, invalid replay or material reliability defects block qualification.

## 10. Apply the prespecified statistical decision

Aggregate the five outcome bins from both disjoint 96-family shards into one 192-pair primary sample.

Use the exact approved pair-aware statistical method, including the existing conservative fallback when applicable.

Report:

- Number of scheduled and completed opening pairs.
- Number of counted games.
- Wins, draws and losses.
- All five pair outcome bins.
- Observed candidate score.
- Two-sided paired 95% interval.
- Relative logistic Elo estimate and transformed interval where finite.
- Unfinished games.
- Engine faults and forfeits.
- Superseded and replacement attempts.
- Independent replay status.
- Clock and resource evidence.
- Statistical method and assumptions.

The mandatory strength qualification gate is:

- All 192 prescribed pairs completed.
- All 384 counted games independently replayed.
- Observed candidate score of at least 55%.
- Lower bound of the paired two-sided 95% score interval above 50%.
- All applicable reliability and correctness requirements satisfied.

Do not weaken this gate.

Do not pool Stage 4B or Stage 5 results into the final sample.

Report historical development results separately as supporting context.

Do not characterize the estimated relative Elo gain as an absolute Lichess rating prediction.

If final qualification fails or remains inconclusive, preserve the complete evidence and report the release gate as blocked.

The holdout remains spent after use.

Do not tune the candidate against these results or conduct a second primary campaign without separate owner authorization and a new independent allocation.

## 11. Complete final correctness and regression verification

Run the applicable comprehensive validation suites from the reviewed repository state.

Include:

- Normal tests in both Go modules.
- Race tests in both Go modules.
- Vet checks in both Go modules.
- Pure-Go native builds.
- Independent Stockfish rules validation.
- Existing independent 596-position legality and transition coverage.
- Repetition and draw handling.
- Perft and terminal-state correctness.
- Search cancellation and ownership.
- UCI protocol behavior.
- Ordinary-search regression.
- Tournament runner recovery.
- Evidence and provenance audits.

Verify that the exact qualified production candidate remains consistent with its frozen playing source.

Preserve all historical records and original evidence inventories.

Do not rewrite historical benchmark labels or regenerate previous observations to hide differences.

Where a routine verification fails because of an actual environment or test-harness issue, preserve the initial failure, diagnose it and record any justified correction.

A necessary production playing-source correction requires separate owner authorization and an appropriate new qualification plan.

Do not silently alter the playing engine after final competitive qualification.

## 12. Final genuine pondering qualification

Genuine default-disabled UCI pondering is a mandatory Pandafish v2.0 release feature.

Retain the Stage 5 implementation and complete the required final qualification checks.

Verify on the frozen candidate:

- Ponder defaults to false.
- No unsolicited speculative work occurs during ordinary default usage.
- Explicit go ponder performs real search work.
- Ponderhit continues the same active search generation.
- Completed search work, accumulated nodes and valid search state remain available.
- Ordinary clock charging begins at receipt of ponderhit.
- Legal predicted opponent replies are emitted where available.
- Incorrect predictions stop and drain correctly.
- Position replacement suppresses stale results.
- Parked workers remain efficient.
- Cancellation and teardown remain responsive.
- Bestmove publication remains exactly once.
- Ordinary-search behavior remains qualified.

Use the established controlled-clock, seeded lifecycle, race and native validation infrastructure.

Reproduce relevant mandatory Stage 5 checks on the exact final candidate without unnecessarily recreating the entire historical development campaign.

Preserve the distinction between functional protocol qualification and measured competitive benefit from enabling pondering.

Do not claim that pondering improves playing strength by a particular amount unless supported by separate competitive evidence.

Keep pondering disabled during the primary final strength match.

## 13. Native M2 sustained runtime and clock qualification

Complete the roadmap's required 30-minute native M2 search and idle soak.

Use a defined, reproducible workload appropriate to the accepted engine.

Include relevant active-search, ordinary idle, pondering, parked-worker, cancellation and lifecycle transitions.

Measure and record:

- CPU utilization.
- Sampled RSS and memory behavior.
- Goroutine and process stability.
- Idle and parked CPU consumption.
- Search throughput.
- Ping and stop latency.
- Worst observed latency.
- Cancellation behavior.
- Process exits or failures.
- Relevant thermal and sustained-load observations where available.

Test unloaded operation and the documented defined shared-host contention profile.

Preserve the established latency and resource qualification targets.

Complete bounded native 3+2 and qualified low-clock checks with pondering enabled and disabled.

Verify both colors and independently replay applicable games.

Record actual clock margins and flag outcomes.

The historical 80 ms + 5 ms profile remains outside the qualified operating envelope. Do not misrepresent that limitation.

The controlled 0–10 ms boundary tests establish functional handling of those inputs, not arbitrary real-time scheduling guarantees.

Diagnose material failures before declaring the runtime gate passed.

Do not treat passing average measurements as sufficient when unexplained genuine clock or lifecycle failures remain.

## 14. Final actual lichess-bot compatibility

Use the pinned actual external lichess-bot client and dependency identities established in Stage 5.

Run the required credential-free offline compatibility checks on the exact final candidate.

Cover:

- Initial ordinary move behavior.
- Legal predicted opponent replies.
- Subsequent ponder search.
- Genuine hit continuation.
- Miss stop and drain.
- Actual-position reconstruction.
- Clock propagation.
- Reconnect behavior.
- Teardown.
- Ponder-disabled control.

Preserve wire evidence, legality checks and observed resource behavior.

Keep first-party validation and orchestration source Go.

Do not access API tokens, private production configurations or live accounts.

Do not start live Lichess games.

Do not substitute a simplified UCI peer for the actual pinned client when reporting real-client compatibility.

## 15. Platform coverage and distribution requirements

Preserve all six established distribution targets:

- Darwin ARM64.
- Darwin AMD64.
- Linux ARM64.
- Linux AMD64.
- Windows ARM64.
- Windows AMD64.

Build using CGO_ENABLED=0 and the established reproducible production flags.

Verify that the final source builds successfully for every target.

Native execution qualification in this stage is authorized on the local Darwin ARM64 M2 only.

Do not access or modify my Raspberry Pi systems, connect over SSH or perform production deployment.

Native Raspberry Pi runtime validation requires separate owner authorization.

Clearly distinguish:

- Native runtime validation.
- Cross-build success.
- Package structural verification.
- Native platform tests that remain pending.

The absence of separately authorized native Pi or Windows runtime testing must not be disguised as completed platform qualification.

Prepare deployment and native smoke-test instructions appropriate to the supported platforms, particularly Linux ARM64 Raspberry Pi.

Preserve standard chess support and existing UCI integration requirements.

Do not introduce additional variants, parallel search, external evaluation networks or new runtime dependencies.

## 16. Prepare the final v2.0 release identity

After the exact frozen v2.0-rc1 candidate passes the final independent strength and mandatory runtime gates, prepare the final v2.0 production identity according to RELEASING.md.

Version-only and release-documentation changes are authorized.

Update the appropriate:

- UCI identity from Pandafish v2.0-rc1 to Pandafish v2.0.
- Handshake expectations.
- README version and completed milestone.
- Example configuration greetings.
- Installation instructions.
- Benchmark examples for using v2.0 as the future reference.
- Release documentation.
- Completed roadmap and research checkpoint.

Do not make playing-policy changes while preparing the final version identity.

Prove that the difference between the qualified RC and final release source is restricted to authorized identity, documentation, packaging and corresponding non-playing validation changes.

Verify normalized production-source parity, fixed-work search parity, UCI behavior and actual client compatibility between the qualified RC and the final version-only rebuild.

Include applicable move, score, completed-depth, node and principal-variation comparisons.

Preserve exact identities for both the tested RC binary and the final release binary.

Do not relabel RC benchmark evidence as if it had been generated by the differently hashed final release executable.

A material playing change requires separate authorization and an appropriate independent qualification plan.

Do not proceed with publication preparations as if such a change were equivalent to a version-only rebuild.

## 17. Prepare reproducible distribution packages

Follow the existing Pandafish release conventions.

Prepare the six platform archives locally:

- tar.gz archives for macOS and Linux.
- zip archives for Windows.

Include the correct platform executable, LICENSE and THIRD_PARTY_NOTICES.md in every archive.

Preserve existing naming conventions where applicable.

Generate:

- SHA256SUMS.
- build-manifest.json.
- Reproducible source and toolchain identity records.
- Per-target binary and archive hashes.
- Appropriate package verification evidence.

Verify:

- Correct executable architecture and target.
- Archive integrity.
- Required license and notice files.
- Correct executable names.
- Version identity.
- Absence of credentials, private configuration files or unrelated artifacts.
- Consistency between the manifest and actual prepared assets.
- Reproducibility under the documented build procedure.

Native-smoke the local Darwin ARM64 distribution executable.

Do not claim native execution of cross-built targets.

Keep compiled binaries and distribution archives outside Git according to the existing repository policy.

Preserve the exact local artifact paths and checksums in the publication handoff.

Do not upload assets to GitHub or publish a release during Stage 6.

## 18. Prepare accurate release documentation

Prepare the complete proposed Pandafish v2.0 release notes and benchmark summaries.

The release should clearly describe:

- Substantial competitive improvement over Pandafish v1.0.
- Independently verified final strength results.
- Improved history-based ordering and guarded reductions.
- Contextual tapered positional evaluation.
- Genuine default-disabled UCI pondering.
- Correctness and search-session lifecycle improvements.
- Improved Go-native tournament and research infrastructure.
- Strict increment clocks.
- Independent replay and durable tournament recovery.
- Supported distribution platforms.
- Practical clock and resource behavior.
- Known limitations and pending native platform coverage.

Use the actual final Stage 6 results, not anticipated values.

Include the required benchmark table structure from RELEASING.md.

Report the exact tested candidate identity, games, opponents, clock settings, results, paired statistical interval and applicable reliability outcomes.

Report Stage 4B and Stage 5 results as separate supporting evidence.

Where useful, include the existing descriptive comparisons against Pandatran and Pandamizu with their sample sizes, uncertainty and configuration caveats.

Do not initiate additional optional external-opponent campaigns merely to embellish the release notes.

Do not imply that Pandafish has surpassed Pandatran or Pandamizu when the available evidence does not establish that.

Do not equate controlled relative Elo with absolute online rating.

Keep the main README concise and link to detailed benchmark and research records.

Use neutral, factual engineering prose.

Preserve all repository wording rules, including the prohibition on the word “maintainer” in PR and release titles or descriptions.

Run the established wording and documentation provenance checks.

## 19. Close the v2.0 research project cleanly

Update the roadmap, research checkpoint, experiment records, supporting documentation and prompt ledger to reflect the completed qualification.

Preserve:

- All historical unsuccessful and inconclusive experiments.
- Original benchmark identities and gates.
- Raw evidence.
- Opening consumption records.
- Independent qualification evidence.
- Document provenance transitions.
- Computational ledgers.
- Rejected experimental source.
- Known limitations.

Record the complete cumulative v2.0 project resource consumption.

Distinguish competitive games from replay, fixture and superseded-start charges.

Explicitly mark the final qualification families as consumed after the campaign.

Do not make them available for subsequent development or confirmation.

Establish the qualified v2.0 release as the future competitive reference once publication is separately authorized.

Document a concise future research entry point for potential v2.x or v3.0 development.

Preserve high-value unresolved research directions, including search efficiency, evaluation efficiency, conversion, practical time management and experimentally supported opportunities.

Record that future development can reuse the qualified Go tournament infrastructure and successful Stage 4B research methodology.

Do not begin future research, implement additional features or launch a new competitive campaign.

## 20. Prepare the publication and deployment handoff

Prepare a durable Stage 6 handoff and release publication runbook.

Include:

- Final Stage 6 gate status.
- Exact frozen RC source and binary identities.
- Final version-only release source and binary identities.
- Complete held-out strength results.
- Statistical decision and interpretation.
- Independent replay and reliability outcomes.
- Final pondering qualification.
- Actual offline lichess-bot compatibility.
- Native runtime and soak results.
- Practical clock qualification.
- Resource measurements.
- All six platform build identities.
- Distribution archive paths and SHA-256 checksums.
- Build-manifest location.
- Proposed GitHub release notes.
- Final project resource consumption.
- Opening consumption status.
- Pending platform runtime checks.
- Known limitations.
- Exact publication and verification steps.

The publication procedure must allow a fresh Codex context to verify the merged release source and prepared packages, create the annotated v2.0 tag, publish the GitHub release and verify the uploaded assets after separate owner authorization.

Follow the existing release-title convention documented in RELEASING.md.

Do not publish anything yourself during Stage 6.

Prepare concise future Raspberry Pi installation and native runtime smoke instructions without accessing or modifying any Raspberry Pi system.

Publication and deployment remain separate operations.

## 21. Explicit release gate

Stage 6 is successful only when:

1. The frozen release candidate passes the complete prespecified 192-pair, 384-game independent final strength qualification.
2. Every counted primary game independently replays.
3. Required correctness and reliability checks pass.
4. Genuine default-disabled pondering remains independently qualified.
5. Mandatory native M2 runtime and clock checks pass.
6. Required actual offline lichess-bot compatibility checks pass.
7. Both Go modules pass applicable normal, race and vet checks.
8. All six pure-Go distribution targets build successfully.
9. The final v2.0 version-only release identity is proven equivalent to the qualified playing candidate.
10. Distribution packages, checksums, manifests and release documentation are prepared and verified.
11. The cumulative evidence, provenance and computational ledgers are accurate.
12. All work remains within the authorized Stage 6 and overall project resource ceilings.

Clearly identify native runtime checks on additional platforms that remain pending separate authorization.

Do not weaken the gate to obtain a release.

If any required condition remains unresolved, report Stage 6 as blocked or incomplete.

Preserve the candidate, evidence and precise blocker for owner review.

## 22. Owner review and final boundaries

Commit the authorized changes.

Push development/v2-stage-6.

Open one focused pull request against main.

Provide a concise completion report containing:

- PR link.
- Explicit Stage 6 gate status.
- Final independent competitive results.
- Relative Elo estimate and uncertainty.
- Correctness and reliability findings.
- Pondering qualification.
- Native runtime and clock results.
- Distribution coverage.
- Final v2.0 source and artifact identities.
- Prepared release assets.
- Stage 6 and cumulative computational consumption.
- Remaining limitations.
- Publication readiness.

Do not merge the pull request.

Do not create or push the v2.0 tag.

Do not create or publish the GitHub release.

Do not upload distribution assets.

Do not start live Lichess games.

Do not access or modify production Raspberry Pi systems.

Do not deploy the engine.

Do not begin Pandafish v2.x or v3.0 development.

Stop at the final Stage 6 owner review gate.

## Final direction

This is the culmination of the Pandafish v2.0 development project.

The earlier stages established rigorous research infrastructure, and Stage 4B demonstrated the value of ambitious competitive development through substantial independently measured strength gains.

Stage 5 delivered genuine pondering and preserved those gains in an exact frozen release candidate.

Stage 6 must now establish the final independent evidence and prepare a reliable, reproducible, honestly documented release.

Be autonomous, thorough and disciplined.

Protect the frozen candidate.

Complete the entire prespecified qualification.

Do not chase additional strength improvements.

Deliver a Pandafish v2.0 release that is demonstrably stronger, technically sound, entirely Go-native and ready for owner-approved publication.

#GOCOOKING

## Stage 6 — Native runtime diagnosis and qualification continuation

The final independent strength qualification is an excellent result. Preserve it and the exact frozen release candidate.

I authorize a focused Stage 6 runtime diagnosis and qualification continuation.

Do not reopen competitive strength development or repeat the consumed final holdout.

Investigate the sustained unloaded ping and stop latency failures, particularly the wire evidence showing that most of the longest stop delay occurred before command handling.

Prioritize resolving this without changing production playing source.

Specifically:

- Investigate Go runtime scheduling, GOMAXPROCS=1, goroutine scheduling, sustained ordinary search, command-reader responsiveness, telemetry overhead and host scheduling behavior.
- Compare GOMAXPROCS=1, GOMAXPROCS=2 and the normal deployment runtime default using the exact unchanged frozen RC.
- Preserve a single chess search worker. Do not introduce parallel chess search.
- Determine whether the constrained single-processor benchmark environment is responsible for the sustained command-response latency.
- Distinguish actual production responsiveness problems from instrumentation or artificial runtime constraints.
- Use bounded diagnostic fixtures before committing to another full sustained soak.
- Preserve the existing 50 ms unloaded and 100 ms contended latency targets.
- Predeclare any revised runtime qualification profile and justify its relationship to normal production usage before running its final validation.
- Preserve the failed original soak evidence and clearly disclose any runtime configuration required to achieve the qualified latency targets.

If a justified runtime configuration resolves the issue without changing the engine's playing policy, verify ordinary fixed-work parity, practical clock safety, genuine pondering, actual offline lichess-bot compatibility and the complete sustained native soak under that configuration.

Distinguish the already qualified competitive GOMAXPROCS=1 profile from any separately qualified recommended deployment profile.

Do not modify production engine source without separate authorization. If a source-level correction is necessary, report the diagnosed mechanism, proposed narrow correction and required independent requalification plan.

The 384-game final strength result and its consumed opening allocation must remain intact.

Continue within the existing Stage 6 and overall project ceilings. I authorize prospective reallocation of unused Stage 6 campaign capacity to this mandatory runtime and release work now that the primary campaign and independent replay are complete. Record the transfer explicitly and preserve adequate closing-validation capacity.

Once all mandatory runtime gates pass, autonomously complete the previously authorized version-only v2.0 transition, source and fixed-work parity verification, six-platform distribution packaging, checksums, release documentation and publication handoff.

Avoid unnecessarily repeating completed tests.

Continue updating PR #50. Do not merge, tag, publish or deploy.

The objective is to resolve the remaining runtime blocker and complete Pandafish v2.0 without jeopardizing its independently qualified competitive strength.

#GOCOOKING
