# Pandafish v2 Stage 3 handoff

**Stage 3 gate unresolved.** Sustained macOS Spotlight and media-analysis
workloads prevented the controlled entry profile and the H1 performance
gate. The accepted playing baseline remains Stage 2. H1 has exact-work
functional parity and awaits qualified timings. The Stage 3 allocations
remain available to finish the gate before Stage 4 authorization.
[Entry plan](../tools/research/validation/v2-stage-3/ENTRY_PLAN.md) ·
[H1 preregistration](../tools/research/validation/v2-stage-3/H1_PLAN.md) ·
[Controlled runbook](../tools/research/validation/v2-stage-3/RUNBOOK.md) ·
[Host observations](../tools/research/validation/v2-stage-3/host-hold.txt)

## Source and binaries

GitHub reports PR #45 merged at `42a03a6da2531107ca3f3cde72e05b3e22733491`
on 2026-12-08. The remote `main` ref matched. The authorized branch
`development/v2-stage-3` starts from that commit. Clean Go 1.25.0 builds
with `CGO_ENABLED=0`, `-trimpath` and `-buildvcs=false` reproduce the
accepted binaries. Local frozen exports and executables are in
`tmp/v2-stage-3/entry-source`, `tmp/v2-stage-3/v1-source` and
`tmp/v2-stage-3/bin`.
[Merged Stage 2 PR](https://github.com/philyawj/Pandafish/pull/45) ·
[Exact owner prompt](../PROMPTS.md#stage-3--search-and-go-native-performance)

| Artifact | Frozen source | darwin/arm64 binary SHA-256 |
| --- | --- | --- |
| Stage 3 entry and accepted engine | `42a03a6da2531107ca3f3cde72e05b3e22733491` | `1ec9c9d3d648f80d57e150ab11abdd51843091e89588c052e1e85099c0422725` |
| Qualified native runner | `42a03a6da2531107ca3f3cde72e05b3e22733491` | `4b873764d1536963031fc17094fb2afd57c044aacf455d1f1a56e8e1556b4853` |
| Original v1.0 final reference | `27a34937c2aaee23d6e22bf60cee9b0075c16ad6` | `085346c77e8d4e0040a9002e4182714a9ff3cab950b6ed4e88b654ffa01624e3` |
| H1 trial engine | `db724e2d8991c7dc0a2d783398e195ee7957f25f` | `7c278dbe7c8dbce501fbed7462e4f3f775cf334f833ed91f2e2ba652a1b91ea0` |

The original released v1.0 executable, the Stage 2 copy of that rebuild,
and the Stage 3 tagged rebuild had the same digest. The restored review
checkout also reproduced the Stage 2 playing binary byte for byte. The
qualified runner retains the Stage 2 clock, recovery and replay behavior. The Stage 2 and
H1 Linux ARM64 cross-build hashes are
`f8934a2f8512b29d56cafdf415a0344e6f4d3bb0fe2cd03d483b1b6bf4d95ddb`
and `929d24cb1f588dd97622a752d71eac1e2fe40c3ee5306cce8b7312283c551ea3`.
[Stage 2 provenance](STAGE_2.md#build-identities-and-validation)

## Opportunity and decisions

The test-only observer and uninstrumented entry engine agree on all
1,145 depth-five warm roots and 43,544,460 nodes. The 20 previously played
trajectories span ten historical opening lines. The observer adds counters
to the unchanged search and provides deterministic opportunity counts. Its
elapsed fields and the H1 functional elapsed fields reflect observed load
and carry no timing gate weight.
[Observer counts](../tools/research/validation/v2-stage-3/opportunity/counts.json) ·
[Unchanged-tree comparison](../tools/research/validation/v2-stage-3/opportunity/parity.json)

| Rank | Opportunity | Benefit, risk and cost | Disposition |
| --- | --- | --- | --- |
| 1 | Restore repetition state from a saved frame | Every nonterminal main and q node with path history saves a normalized hash query, map lookup and two fingerprint evaluations. Strictly nested state has focused cancellation and irreversible-reset controls. Low code and validation cost. | H1 implemented. Exact parity passed. Controlled elapsed, allocation and RSS gate pending. |
| 2 | Low-cost quiet cutoff history after existing hints | Later nonchecking quiet-suffix moves supplied 46,911 of 3,384,939 main cutoffs (1.39%). Previously learned winners appeared in 2,371,296 of 21,985,092 suffix scouts (10.79%). The signal is diffuse against a prior failed cost result. | Deferred at opportunity review. No revised implementation rationale or strength screen. |
| 3 | Guarded late quiet reductions | The narrow-parent, fifth-or-later index and nonchecking quiet-suffix guards reach 61,683 scouts. Their nonoverlapping spans account for 3,054,860 nodes (7.02%) before verification. Broader guards might increase coverage and raise selective risk. | Deferred at opportunity review. The broader predecessor had mixed strength results. |

Pandamizu S4-H1 confirmed quiet cutoff history and S4-L1 confirmed guarded
LMR on their respective playing parents. The earlier Pandafish positive
history trial saved 5.88% of nodes in its public depth-four cohort and
missed its 15% elapsed gate. The signed warm trial saved 5.63% of nodes
and missed its cost gate. The broader quiet-count scout trial reduced
work substantially and scored 57% against its parent and 45% against
Skill 3 in the historical screen. Those cohorts and guards differ from
the Stage 3 opportunity study. A second exact-work hypothesis would
require the planned baseline profile to locate a distinct hotspot.
[Pinned Pandamizu evidence](https://github.com/philyawj/Pandamizu/blob/1d1ca651fb2a4c66e22612f3e85ad9281a0d51fe/docs/EXPERIMENTS.md) ·
[Positive history](../tools/benchmark/research/v0.22-quiet-history/README.md) ·
[Signed history](../tools/benchmark/research/v0.22-history-malus/README.md) ·
[Quiet scouts](../tools/benchmark/research/v0.23-quiet-scouts/README.md)

## Correctness and qualification

H1 restores the pre-push count and fingerprint directly from the saved
frame when recursion unwinds. The 36 cold signatures and all warm
signatures match completed depth, move, score and nodes. The native UCI
comparator matches seven depth probes with available PV fields, the ordinary
transcript and legacy ponder behavior. The focused tests exercise repetition and mate precedence,
irreversible children, cancellation, cache contexts and both legal and
pinned en passant.
[Cold parity](../tools/research/validation/v2-stage-3/h1/cold-parity.txt) ·
[Warm parity](../tools/research/validation/v2-stage-3/h1/functional-warm-parity.json) ·
[UCI parity](../tools/research/validation/v2-stage-3/h1/native-parity.json) ·
[Focused tests](../tools/research/validation/v2-stage-3/h1/focused.txt)

Both actors passed normal, race and vet checks in both Go modules, native
and Linux ARM64 pure-Go builds, seven independently pinned Stockfish 19
rule vectors, and the recovery fixture with independent replay. The first
entry race invocation discovered the generated research overlay as a
standalone Go package. The repository packages passed in that attempt.
Moving the scratch overlay into an underscore-prefixed path kept it out
of `go test ./...`, and the complete rerun passed.
[Initial race attempt](../tools/research/validation/v2-stage-3/entry-root-race-initial.txt) ·
[Passing entry race](../tools/research/validation/v2-stage-3/entry-root-race.txt) ·
[Passing H1 race](../tools/research/validation/v2-stage-3/h1/root-race.txt)

The repository evidence audit passed 70 inventories and 4,852 entries.
Its supplied inputs cover all tracked evidence and exclude the optional
historical v0.19 release attachment.
[Stage 3 evidence inventory](../tools/research/validation/v2-stage-3/inventory.json)

H1's original source remains available for the frozen gate. The PR keeps
the accepted Stage 2 engine and runner source. Performance qualification
is pending. Competitive play and integrated comparison apply only if a
behavior-changing candidate advances.

## Compute and opening ledger

Measured receipts sum to 0.1005 aggregate CPU-hours and 0.0179 occupied
benchmark host-hours across functional workloads. The Stage 3 debit is
0.13 CPU-hours, 0.02 host-hours and 120 fixture starts, including an
allowance for untimed setup, evidence processing and all five normal/race
root invocations. No native competitive game started. Remaining Stage 3
capacity is 11.87 CPU-hours, 5.98 host-hours and 1,080 starts.
[Go ledger tool](../tools/research/validation/v2-stage-3/ledger.go) ·
[Measured receipts](../tools/research/validation/v2-stage-3/ledger.json)

The 96 Stage 3 screening families and 128 confirmation families are unused.
The existing integrated and optional transfer allocations are also unused.
Stage 4's 96 screening and 128 confirmation families stay available after
separate authorization. Development diagnostics used only historical or
synthetic inputs. All 192 final families remain sealed and unplayed, with
ciphertext SHA-256
`586da557c45c548d95638102dc5519efbe8f1a63625199872bcf2f8c2eb6c9f1`.
The entire Stage 6 compute reserve is intact.
[Opening allocation and commitment](STAGE_2.md#opening-allocations-and-final-commitment)

## Remaining work at owner review

1. Complete Stage 3 on an AC-powered, quiet M2 window. Run the fixed-work
   and timed entry profiles, then qualify or reject the immutable H1 trial
   with the predeclared thresholds. Leave Stage 2 in place if H1 misses.
2. Reassess the remaining exact-work or search candidates from that profile.
   Keep the original three-hypothesis cap and Stage 3 ledger. The two
   deferred search leads require new evidence before implementation.
3. After the Stage 3 gate, merge and fresh Stage 4 authorization, start
   from the accepted engine and diagnose one evaluation failure class.
   Prefer one isolated tapered pawn or pawn-safe mobility term only after
   measuring its activation, search cost and tactical boundaries. Keep the
   Stage 4 confirmation cohort untouched until a candidate screens in.
