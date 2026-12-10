# Contributing

Bug reports, suggestions and focused pull requests are welcome.

The [README](README.md#milestones-and-plans) describes the qualified v2.0
milestone. The [v2 roadmap](PANDAFISH_V2_ROADMAP.md) defines the controlled
stages and owner review gates. The [version history](docs/HISTORY.md)
preserves earlier milestones. Discuss larger changes outside that stage
process in an issue before implementation.

Keep pull requests focused, describe the change and include its validation.
The README covers setup; [engine behavior](docs/ENGINE.md) and
[Lichess setup](docs/LICHESS.md) provide the detailed operating guides.
All repository program, test and research source must be Go. Follow the short
[agent guidance](AGENTS.md). Use neutral, factual engineering prose without
first-person voice or personal framing, and exclude its prohibited role word
from PR/release text.

For changes intended to improve playing strength, follow the
[v2 benchmark protocol](tools/benchmark/README.md#v2-qualification-protocol)
when the increment lane is qualified. Include candidate and baseline
identities, commands, settings, complete results and limitations. Historical
three-opponent fixed-movetime results keep their original gates. Include
focused positions that exercise changes in behavior.

For Go changes, format changed files and run tests, race checks and vet in
both modules, then build the engine and check whitespace:

```sh
go test ./...
go test -race ./...
go vet ./...
go -C third_party/chess test ./...
go -C third_party/chess test -race ./...
go -C third_party/chess vet ./...
CGO_ENABLED=0 go build -o pandafish .
git diff --check
```

Engine changes also need local UCI/client integration checks. No live games start
as part of validation. Keep credentials, private configuration, compiled binaries
and private scratch handoff files out of commits. Commit the compact
repository handoff for a v2 stage. Documentation-only PRs check whitespace,
references and historical document provenance. Inspect `git diff --cached`
before publishing.

Follow the [release workflow](RELEASING.md) when preparing and publishing a version.
