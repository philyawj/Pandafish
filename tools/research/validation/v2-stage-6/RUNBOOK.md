# Stage 6 qualification operations

Use the [frozen protocol](PLAN.md), the original
[recovery rules](../../../../docs/STAGE_2.md#recovery-and-pair-analysis)
and the exact candidate and runner pins in the plan. The helper inherits
the native process access needed for RSS samples. Set `GOCACHE` to a writable
workspace directory if the default Go cache is protected.

## Primary campaign and recovery

The first launch and any partial runs remain in
`tmp/v2-stage-6/private/campaign/slot-1` and `slot-2`. Those directories hold
the original manifests, attempt files, checkpoints, compact PGNs and clock
records, plus their raw response streams. The adjacent `frozen` directory
holds the prediction of each journal manifest with its existing Stage 2
shard inputs. Preserving these directories permits recovery without opening
the key again. Store them under owner-local access. The tracked receipts
identify the corresponding unmodified evidence by checksum.

On a verified host interruption, check `play-host.txt`, both stop receipts,
and the durable start/result files. A gracefully interrupted result already
identifies the affected epoch. A missing result requires `increment-resolve`
and supporting infrastructure evidence before resumption. Do not replace
engine faults with new outcomes. Keep the original game, CPU and wall caps.

From the repository root, build the test harness and run the applicable
phase on the qualified host. In the original run the initial freeze and
play used the original helper from `f046867`. Follow-on helper changes are
test-only and the competitive runner always uses the Stage 2 executable.
The [validated host amendment](HOST_POLICY.md) applies to later phases.
Keep the passed development fixture decision in
`tmp/v2-stage-6/host-validation/identity-decision.json` and the original
amendment timestamp in `tmp/v2-stage-6/receipts/host-policy-activation.json`
when recovering the same campaign from a fresh context.

```sh
export PANDAFISH_STAGE6_DIR="$PWD/tmp/v2-stage-6"
GOTOOLCHAIN=go1.25.0 go test -c -trimpath -tags stage6qualification \
  -o "$PANDAFISH_STAGE6_DIR/bin/stage6-runtime.test" ./tools/benchmark
GOMAXPROCS=1 caffeinate -i "$PANDAFISH_STAGE6_DIR/bin/stage6-runtime.test" \
  -test.run '^TestStage6PrimaryResume$' -test.v -test.timeout 4h
GOMAXPROCS=1 caffeinate -i "$PANDAFISH_STAGE6_DIR/bin/stage6-runtime.test" \
  -test.run '^TestStage6PrimaryReplay$' -test.v -test.timeout 30m
"$PANDAFISH_STAGE6_DIR/bin/stage6-runtime.test" \
  -test.run '^TestStage6PrimaryDecision$' -test.v
```

Capture each outer command with `/usr/bin/time -p` and a new receipt.
The resume helper checks the native journal identities against the
prelaunch freeze and debits the shared wall time already spent. The
selected resume command is `increment -resume -dir DIRECTORY` for each
unfinished slot. Run the replay and decision steps after both shards
have finished. Preserve logs at each interruption, retain all started
and counted IDs, and record the reason before a subsequent resume.

## Native runtime and integration

The sustained soak uses one exact RC process for ten cycles of 45 seconds
each in ordinary idle, ordinary infinite search, active pondering and
parked depth-one pondering. The last five cycles include a second engine
under the existing Stage 5 one-processor `go infinite` contender profile.
It samples process CPU and RSS every five seconds, pings throughout the
phases, and records nodes and latency on `stop` and `ponderhit`. Position
replacement cancels the parked worker and checks for stale publication.
Normal and race seeded in-process UCI tests check live goroutine counts
across repeated lifecycle transitions. The exact native binary's PID, RSS
and CPU samples cover the full soak. Its Go scheduler diagnostics sample
live goroutines every two minutes through the same executable. Keep the
panel of trace-off latency/resource tests as an independent measurement.
The soak controller records power, thermal and host-load samples outside
the engine process and stops a contaminated attempt. Preserve its partial
evidence before retrying the full soak in a qualified host window.
The initial run exposed a capture mismatch because the tournament pipe
reader intentionally filters UCI `info` lines. The corrected soak
reads nodes from the frozen engine's built-in wire recorder after the
pipe-timed `bestmove`, with the same workload and latency targets. The
wire receipt also locates latency between command send, handler, final
result write and pipe reader. Keep both attempts with their own labels.

Run the existing native latency, resource and practical-clock tests against
the exact RC. The 3+2 and 5+0.05 tests are bounded prefixes independently
checked through the Stockfish rules oracle. Preserve raw trace files and
report flags, actual margins, coverage on both colors and the ponder setting.
Use the 0–10 ms controlled-clock tests as functional evidence.
The historical 80 ms + 5 ms profile remains outside qualification.

```sh
export PANDAFISH_PONDER_BIN="$PANDAFISH_STAGE6_DIR/bin/rc-darwin-arm64"
export PANDAFISH_STOCKFISH=/opt/homebrew/bin/stockfish
export PANDAFISH_STOCKFISH_SHA256=dc2f18c34ae962dff591b66147d220ec06e61d756b93d8a4f5e04fd8e55c251f
GOMAXPROCS=1 caffeinate -i "$PANDAFISH_STAGE6_DIR/bin/stage6-runtime.test" \
  -test.run '^TestStage6NativeSoak$' -test.v -test.timeout 33m
GOMAXPROCS=1 caffeinate -i "$PANDAFISH_STAGE6_DIR/bin/stage6-runtime.test" \
  -test.run '^TestPonderNative(Latency|ResourceUse|Clocks)$' -test.v -test.timeout 6m
```

For the actual-client loopback fixture, use the
[Stage 5 procedure and pins](../v2-stage-5/RUNBOOK.md#feature-safety).
Test the RC and the later version-only executable separately. Keep each
fixture's output and wire records. Use the unmodified pinned client export
and an existing pinned dependency environment. The fixture uses a Go
loopback service and an empty token. Retain the observed legal plies,
reconnect, clock, hit and shutdown evidence.

## Packaging and publication handoff after qualification

After the RC passes the strength and mandatory runtime gates, commit the
authorized version-only engine change. Record that commit and tree, and
export the exact source by `git archive`. The Go packaging helper reads
that export and builds six CGO-disabled targets under Go 1.25.0. It verifies
build metadata, executable format and machine, version string, archive
layout and the bytes of all three required files. Run it again from a
second clean export and compare all assets, `SHA256SUMS` and the manifest.
Use the manifest source entries and license hashes to verify the source
again after the release PR is merged. Use the archived macOS ARM64 engine
for a native UCI smoke. The other five targets have cross-build and
structural coverage. Pi and Windows native runtime require separate access.

Run from the checkout after the version-only source is approved for
packaging. Set `release_commit` to the verified release-source commit.
Use new local output paths for each invocation.

```sh
release_tree=$(git rev-parse "$release_commit^{tree}")
release_work="$PWD/tmp/v2-stage-6"
mkdir "$release_work/source/release" "$release_work/source/release-reproduction"
git archive "$release_commit" | tar -xf - -C "$release_work/source/release"
git archive "$release_commit" | tar -xf - -C "$release_work/source/release-reproduction"
GOTOOLCHAIN=go1.25.0 go run tools/research/validation/v2-stage-6/package.go \
  -source "$release_work/source/release" -commit "$release_commit" \
  -tree "$release_tree" -out "$release_work/distribution"
GOTOOLCHAIN=go1.25.0 go run tools/research/validation/v2-stage-6/package.go \
  -source "$release_work/source/release-reproduction" -commit "$release_commit" \
  -tree "$release_tree" -out "$release_work/distribution-reproduction"
diff -qr "$release_work/distribution" "$release_work/distribution-reproduction"
(cd "$release_work/distribution" && shasum -a 256 -c SHA256SUMS)
```

After separate publication authorization, follow
[Releasing Pandafish](../../../../RELEASING.md#tag-and-publish-after-merge).
Verify the merged source against the release manifest, confirm local artifacts
and the unused version, then create the annotated `v2.0` tag on the merged
release commit. The release title is `v2.0`. Attach the six archives plus
`SHA256SUMS` and `build-manifest.json`. Download the eight uploaded assets
into a fresh directory, verify their hashes against the prepared copies,
and verify the annotated tag and release target against the approved merge.
Deployment requires separate authorization.

After the owner merges the qualified release PR and separately authorizes
publication, fast-forward `main`, verify the approved merged source and
verify the prepared asset digests from the handoff. Check the version is
unused locally and remotely before running the tag command. Set
`release_notes` to the approved notes and `assets` to the verified local
distribution directory.

```sh
PANDAFISH_RELEASE_SOURCE="$PWD" \
PANDAFISH_RELEASE_MANIFEST="$assets/build-manifest.json" \
  GOTOOLCHAIN=go1.25.0 go test -count=1 -run '^TestReleaseSourceManifest$' ./tools/research
(cd "$assets" && shasum -a 256 -c SHA256SUMS)
git tag -a v2.0 -m 'v2.0: independently qualified Pandafish release'
git push origin refs/tags/v2.0
gh release create v2.0 --verify-tag --title v2.0 --notes-file "$release_notes" \
  "$assets"/Pandafish-v2.0-*.tar.gz "$assets"/Pandafish-v2.0-*.zip \
  "$assets/SHA256SUMS" "$assets/build-manifest.json"
```

Verify `git cat-file -t v2.0` returns `tag` and `git rev-parse 'v2.0^{}'`
returns the approved merged commit. Verify the same peeled commit on
the remote. Download the release assets to a new empty directory using
`gh release download v2.0 --dir DIRECTORY`. Check the six downloaded
archives against both the published and local checksum lists and use
`cmp` on the downloaded checksum list and build manifest against the
approved copies.

### Raspberry Pi native verification after separate access approval

Use a 64-bit Raspberry Pi OS or compatible ARM64 Linux system. Verify
`uname -m` reports `aarch64`, then verify the Linux ARM64 archive in a
local staging directory and extract it. These commands run on the target
after separate authorization.

```sh
sha256sum -c --ignore-missing SHA256SUMS
tar -xzf Pandafish-v2.0-linux-arm64.tar.gz
cd Pandafish-v2.0-linux-arm64
./pandafish
```

Send `uci`, `isready`, `position startpos` and `go depth 4` as separate
lines. Expect `id name Pandafish v2.0`, `Ponder` default `false`, `uciok`,
`readyok` and a legal `bestmove` before sending `quit`. Verify exit status
and confirm the binary checksum matches the manifest. Run bounded offline
ponder hit, miss and practical-clock checks on stable power before any
bot change. Record the Pi model, OS, CPU temperature and throttling,
RSS, observed response times and remaining clock margins. Verify native
runtime behavior before approving deployment.
