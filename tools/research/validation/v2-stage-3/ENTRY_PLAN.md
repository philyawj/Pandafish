# Stage 3 entry measurements

Entry commit `42a03a6da2531107ca3f3cde72e05b3e22733491` is the merge of
PR #45. Go 1.25.0 on darwin/arm64, `CGO_ENABLED=0`, `-trimpath` and
`-buildvcs=false` reproduce the accepted Stage 2 engine and qualified runner.

| Artifact | SHA-256 |
| --- | --- |
| Stage 2 engine | `1ec9c9d3d648f80d57e150ab11abdd51843091e89588c052e1e85099c0422725` |
| Qualified increment runner | `4b873764d1536963031fc17094fb2afd57c044aacf455d1f1a56e8e1556b4853` |
| v1.0 reference, released artifact and tagged rebuild | `085346c77e8d4e0040a9002e4182714a9ff3cab950b6ed4e88b654ffa01624e3` |
| Stockfish 19 rules oracle | `dc2f18c34ae962dff591b66147d220ec06e61d756b93d8a4f5e04fd8e55c251f` |
| Sealed Stage 6 schedule | `586da557c45c548d95638102dc5519efbe8f1a63625199872bcf2f8c2eb6c9f1` |

The entry repository tree is `a81d1a16f726bb7f1d1169cf1c60e43f9920981f`.
Its chess tree is `37d6829bae2ec72ae66287b503eb4f73b621f882`, including the
Stage 2 PGN fix for replay of drawn movetext. The original match binaries
and their provenance remain in the [Stage 2 handoff](../../../../docs/STAGE_2.md).

Use `GOMAXPROCS=1` and one search worker on Apple M2 on AC power with
Low Power Mode off and a clear thermal and workload preflight. Keep other
builds, tests and profiling off the host during each controlled batch.
Capture power, active workload and thermal status at batch boundaries.

Start with the existing `BenchmarkCandidateProfile` using the 18 fixed
[development positions](entry-positions.json). The listed opening lines
extend legacy-book development prefixes. The repetition and special-move
positions are synthetic functional witnesses. These positions have no role
in competitive confirmation. Run a depth-four CPU/heap profile with 720
fixed iterations, then run three unprofiled depth-four batches with 360
iterations apiece to establish timing spread and allocation. Probe all
positions at exact depth four and five with `TestCandidateFixedWork` and
retain nodes, scores and root moves. Bound each profile invocation to 90
seconds and the entire diagnostic to 0.25 local CPU-hours and 0.25 host-hours.

Use the existing warm iterative workload on 20 historical trajectories for
search-context parity and representative confirmation of any exact-work
gain. Add a bounded timed diagnostic targeting production stop behavior
and work distribution when relevant to the chosen opportunity. Exact-work
timing decisions use uninstrumented alternating batches with fixed work.
Profile or instrumentation timings only describe the corresponding run.

The out-of-tree [opportunity observer](entry_opportunity.go) adds counters
to the frozen search through a Go overlay. Generate with `-source` pointing
at the clean Stage 3 entry export and `-out` outside the module or in an
underscore-prefixed scratch directory. Compile with `go test -c -trimpath
-overlay DIRECTORY/overlay.json` in the export. Run `TestStage3EntryOpportunity`
and the stock `TestResearchWarmWorkload` with the documented historical
trajectory, `WARM_DEPTH=5`, `WARM_MODE=search` and distinct output paths.
Use `PANDAFISH_OPPORTUNITY` for the observer's count summary and
`warm-report --pairs 1 --exact` to verify unchanged depth, moves, scores and
nodes across all roots. The counters use the frozen full search results.
Guarded scout coverage counts nodes visited in outermost eligible spans
without double-counting nested spans. It supplies a ceiling before rechecks.
The functional counts and parity can run under load without qualifying the
incidental elapsed figures. The opportunity runs had observed system load.

The competitive reservation is one 128-pair confirmation on two qualified
slots. Stage 2's stressed 384-game forecast scales to about 1.8 occupied
hours before Stage 3 recovery allowance. Hold 2.6 host-hours, 5.0 CPU-hours
and up to 320 starts for that campaign and recovery. Reserve up to 30 host
minutes, 1 CPU-hour and 80 starts for each 32-pair screen, with one or two
qualified slots. Freeze exact invocations, seeds, the opening slice and
budgets before dispatch. 53% score plus reliability advances a screen.
Confirmation requires at least 55% and a paired 95% lower bound above 50%.
This entry diagnostic starts no competitive games.
