# Pandafish v2.0 owner review and publication handoff

**Stage 6 passed.** PR #50 is the owner review boundary. The prepared assets
are local. Merge and publication require owner approval. Deployment and
live traffic require separate authorization.
[Stage 6 qualification](../../../../docs/STAGE_6.md)

## Strength and native qualification

The byte-for-byte RC scored **80.34%**, with **283 wins, 51 draws and 50
losses** against original v1.0 at 10+0.1, across all 192 reversed-color
families and 384 counted games. The five pair bins were 4 / 7 / 36 / 42 /
103. The exact paired 95% interval was 76.69%–83.85%. The relative logistic
Elo estimate was +244.5 (+206.9 to +286.2), specific to the measured matchup
and clock. Every counted game replayed independently. Counted unfinished
games, forfeits, engine faults and forced exits were all zero. The valid
games include the recovered pairs. Minimum pre-increment margin was
766.45 ms and peak RSS was 20,192 KiB. The final allocation is consumed.
[Held-out decision and immutable receipts](../../../../docs/STAGE_6.md#independent-held-out-decision)

The release qualifies normal Go scheduling on the Darwin ARM64 M2 with
`GOMAXPROCS` unset. Go selected eight logical processors and the engine used
one chess search worker. The competitive profile uses `GOMAXPROCS=1`.
Both initial one-processor soaks and their latency failures are preserved.
The deployment soak ran for 31 minutes 15 seconds with ping/stop p99 of
0.610/0.648 ms unloaded and 0.213/0.215 ms under one active contender.
Worst ping or stop was 0.719 ms. RSS peaked at 16,080 KiB, the live
goroutine count stabilized at 15–16, and idle and parked phases each stayed
below 0.24% of one core. Processes exited cleanly.
[Runtime profile and original failures](RUNTIME_CONTINUATION.md)
· [Deployment runtime receipts](deployment-runtime)

Practical 3+2 and 5+0.05 prefixes checked both colors and ponder states
independently, with zero flags and minimum margins of 157.095 s and
3.668 s. The first 5+0.05 Black control ended on independently verified
checkmate before its required turn count. The corrected synthetic peer
completed all turns under the same clock rules. The original evidence
stays available. The 80 ms + 5 ms clock is outside qualification. The
controlled 0–10 ms boundary tests establish protocol behavior on those
inputs. Actual credential-free offline lichess-bot compatibility passed on
both the RC and the final archive executable, including hit continuation,
miss drain, clocks, actual-position rebuild, reconnect and teardown.
Pondering defaults to off. The recorded hit retains real search work.
[Practical clock and client receipts](deployment-runtime) · [Final client receipts](release-verification)

Both Go modules passed normal, race and vet checks. Independent Stockfish
rules validation, the 596-position transition corpus, repetition and draw
tests and the runner's recovery and provenance checks passed. The local
native run covers Darwin ARM64. Native tests on Darwin AMD64, Linux ARM64,
Linux AMD64, Windows ARM64 and Windows AMD64 remain pending. That includes
Raspberry Pi runtime and clock checks.
[Final verification receipts](release-verification)
· [Raspberry Pi smoke procedure](RUNBOOK.md#raspberry-pi-native-verification-after-separate-access-approval)

## Exact source and binaries

| Identity | Value |
| --- | --- |
| Frozen RC commit | `f316477032f50615a445d3f40203fe8b895ebc07` |
| Frozen RC tree | `a732e30e42d0a84b366e8bdb8e8e7a993df43fb9` |
| Frozen RC Darwin ARM64 SHA-256 | `20b950cb52a12376799162af1b05242a597d47c69f2cd91304166fa1a068932b` |
| Frozen RC Linux ARM64 SHA-256 | `07e36c3fe255b4c1c36704799967da72cafccc39db2486bc864e00c3d5ed521b` |
| Final v2.0 build commit | `9d014da7832e944b25617895bebaaa5b4744e5d6` |
| Final v2.0 build tree | `9819f4e37b9222f3166d2a26207e068655c7ca61` |
| Shared chess backend tree | `193413bc24472ec97184d05c49efa98117f7dc6b` |
| Original v1.0 reference commit | `27a34937c2aaee23d6e22bf60cee9b0075c16ad6` |
| Original v1.0 Darwin ARM64 SHA-256 | `085346c77e8d4e0040a9002e4182714a9ff3cab950b6ed4e88b654ffa01624e3` |
| Qualified native runner SHA-256 | `4b873764d1536963031fc17094fb2afd57c044aacf455d1f1a56e8e1556b4853` |
| Stockfish 19 replay oracle SHA-256 | `dc2f18c34ae962dff591b66147d220ec06e61d756b93d8a4f5e04fd8e55c251f` |

The release manifest covers 57 production files and module records plus
two license files. Normalizing the UCI name in `main.go` makes all 57
production entries byte-identical to the frozen RC. The handshake
expectation and example greetings are the two other files in the
version-only commit. Seven fixed-work requests matched the RC under the
deployment profile across move, score, completed depth, nodes and available
PV. The UCI option and ponder lifecycle transcript matched after normalizing
the name. The archive executable identified itself as Pandafish v2.0,
advertised default-disabled pondering and passed the native smoke.
[Source comparison](release-verification/release-source-parity.txt)
· [Fixed-work signatures](release-verification/release-fixed-work-signatures.json)
· [Native smoke receipt](release-verification/release-native-smoke.txt)

## Local release assets

The prepared directory is
`/Users/philyawj/projects/Pandafish/tmp/v2-stage-6/distribution`.
Use the six files below together with its `SHA256SUMS` and
`build-manifest.json`. Every archive contains the platform executable,
`LICENSE` and `THIRD_PARTY_NOTICES.md`. The two clean Git source exports
with Go 1.25.0, `CGO_ENABLED=0`, `-trimpath` and `-buildvcs=false`
produced byte-identical binaries, archives, checksum lists and manifests.
All six package entry sets, version strings, formats and architectures
were verified.

| Archive filename | Binary SHA-256 | Archive SHA-256 |
| --- | --- | --- |
| `Pandafish-v2.0-darwin-amd64.tar.gz` | `685232b6b2aea74a37fb3666e4fab1ac579b97118fbaa8dc338b415f28a26cfc` | `071fb086fceeac921f19af1ab94a185163841e8f2b67c9c071e79dc6537723df` |
| `Pandafish-v2.0-darwin-arm64.tar.gz` | `be15ccfc3ac99fd660f3e5cd87c60ba08d8ca4b69f66bc89c09fae6f684ea0c7` | `0d14b8cb543a6283cc161ef1f3b2d64738e6b58f8281b6bcfac6a14f89f41a41` |
| `Pandafish-v2.0-linux-amd64.tar.gz` | `a5b3f2297ed323ec9bd834721c59f0b6fc1285cdf736070b161ad954670b80ff` | `69dc16e07920b444482bf0c71aafdff7c3b3a39b068326ddfe4322a27e3d3024` |
| `Pandafish-v2.0-linux-arm64.tar.gz` | `2a213785ea470e890fd157230cd4676393b78d3d6118fe8a457650ee7bf343c0` | `64a03226a581a40aef9deb720bc4ad450c7344751683f648fd60b43c1669b841` |
| `Pandafish-v2.0-windows-amd64.zip` | `1a99a06c1368b4619a31d29a4891a9dbeaa17be06fe2313d49db6a67c1479171` | `2b2d88329bd379c3d933af52aea6745e3b9c76867483138d69c39845f47aee81` |
| `Pandafish-v2.0-windows-arm64.zip` | `7c1f1061edb1b8419718dc14ce8c196de20d1ae5cbd37c55b0577268ffa87f65` | `428955e46a485a48dbd684105ebb66738a3400fd1ce0901f09068d3d4d52f2b0` |

| Verification file in the same directory | SHA-256 |
| --- | --- |
| `SHA256SUMS` | `9ebb2f9986f1f2859e52513df1b05c30c59d4cfa0d839e03acbec52b9b936dd6` |
| `build-manifest.json` | `58b79e4a124deb180cb62259358de6c66985a903c7c79d7f8f946598571778e7` |

[Build manifest](release-verification/build-manifest.json)
· [Archive checksums](release-verification/SHA256SUMS)
· [Package reproduction](release-verification/release-reproduction-compare.txt)

Follow the [publication runbook](RUNBOOK.md#packaging-and-publication-handoff-after-qualification)
after the owner merges the PR and authorizes publication. It covers verifying
merged source and local artifacts, creating the annotated `v2.0` tag,
publishing the GitHub release titled `v2.0`, and downloading and verifying
all eight attachments. Use the [proposed release notes](PROPOSED_RELEASE_NOTES.md).
The release workflow and the separate native Raspberry Pi smoke procedure
are recorded in the same runbook.

The [closing resource record](RESOURCE_ACCOUNTING.md) tracks Stage 6 and
project consumption, including the transfer, fixtures and recovery. The
original private journals remain in `tmp/v2-stage-6/private`. Use new
independent opening families and the published v2.0 artifact as the reference
for separately approved future research.
