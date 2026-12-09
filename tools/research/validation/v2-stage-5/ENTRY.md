# Stage 5 entry identities

GitHub reported [PR #48](https://github.com/philyawj/Pandafish/pull/48)
merged into main at `3a782c8a330ea1ed9f32daae6642daff50a41abb`.
The remote main ref matched. H5 is an ancestor of that merge. The only
Go changes from H5 to the merge were fixes to historical test labels.
The stage uses the exact entry prompt in the [prompt ledger](../../../../PROMPTS.md#pandafish-v20--stage-5-integrated-strength-development-genuine-pondering-and-release-candidate-qualification).

Each artifact uses a clean source export and Go 1.25.0. Build with
`CGO_ENABLED=0 go build -trimpath -buildvcs=false` and separately build
the runner from its pinned source using `./tools/benchmark`. Set
`GOOS=linux GOARCH=arm64` for the Linux cross-build.

| Artifact | Source commit | Reproduced SHA-256 |
| --- | --- | --- |
| H5 Darwin ARM64 | `4257dbbc06f85cd9400d5f6f151f85f1c12f5633` | `81b8495fd5a31a3bd70606bbe8a8171e2002a61318cbb3313e8c40ecda99019b` |
| H5 Linux ARM64 | Same | `8078347b3be1c6c3f4bc26c383fb84f18e29b0f65a5f807f57803d3c7ef7d7a8` |
| Original v1.0 Darwin ARM64 | `27a34937c2aaee23d6e22bf60cee9b0075c16ad6` | `085346c77e8d4e0040a9002e4182714a9ff3cab950b6ed4e88b654ffa01624e3` |
| Qualified runner Darwin ARM64 | `42a03a6da2531107ca3f3cde72e05b3e22733491` | `4b873764d1536963031fc17094fb2afd57c044aacf455d1f1a56e8e1556b4853` |

H5 tree `99367ce91db1f687c32e53a6891187a00ceddc7c`, with chess
tree `193413bc24472ec97184d05c49efa98117f7dc6b`, matches the
[accepted handoff](../../../../docs/STAGE_4B.md#accepted-playing-baseline).
The initial runner build from H5 had a different hash
(`899541a5810d601b2676353187aba618e53efd904d97a8a76e868d92c8fd2ea5`).
Rebuilding the Stage 2 runner from its qualified source pin reproduced
the historical hash. The Stage 5 competitive lane uses that qualified
binary.

The four Stage 5 opening allocations retain their recorded counts and
the Stage 6 ciphertext retains the SHA-256 recorded in the [protocol](PLAN.md).
Entry accounting retains the cumulative [Stage 4B debit](../../../../docs/STAGE_4B.md#resource-consumption).
