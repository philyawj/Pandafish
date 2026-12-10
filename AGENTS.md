# Working on Pandafish

All first-party engine, tool, test and research source is Go. Do not add
Python, shell or other language source, including disguised files or embedded
script fixtures. Data, documentation and configuration are permitted.
Production builds use CGO disabled. Native Go race checks and optional pinned
external validation executables are development tools.

Start with [README.md](README.md), [CONTRIBUTING.md](CONTRIBUTING.md) and the
[research checkpoint](docs/RESEARCH_CHECKPOINT.md).
For v2 follow the [roadmap](PANDAFISH_V2_ROADMAP.md) and
[research workflow](docs/RESEARCH_WORKFLOW.md). Each stage requires explicit
owner authorization, a fresh GPT-6.2-Sol High context, a dedicated branch,
a frozen baseline, a bounded budget and a durable handoff. Work autonomously
within scope. Commit, push and open the stage PR when authorized. Stop for
owner review. Merge, the next stage, publication, deployment and live games
require their own authorization.

Reuse the [Go tools](docs/RESEARCH_TOOLING.md) and
[native runner](tools/benchmark/README.md). Test one hypothesis at a time.
For Stage 4B this includes preregistered coherent packages, provisional
stacks and the prospective [Stage 4B protocol](tools/research/validation/v2-stage-4b/PLAN.md).
For Stage 5, use the [Stage 5 protocol](tools/research/validation/v2-stage-5/PLAN.md)
and qualify pondering separately from marginal strength.
Preserve failed attempts, raw evidence, historical gates and provenance.
Distinguish correctness, exact-work efficiency, strength and integration.
Run the applicable checks in both the root and nested chess module when
changing Go. See the [backend](docs/CHESS_SEARCH_BACKEND.md),
[recording guide](tools/lichess/README.md) and [release workflow](RELEASING.md).

Use neutral, factual engineering prose without first-person voice or personal
framing. Never use the word “maintainer” in PR or release titles or descriptions.
