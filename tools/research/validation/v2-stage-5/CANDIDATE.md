# Stage 5 release-candidate identity

The frozen playing commit is
`f316477032f50615a445d3f40203fe8b895ebc07`. Its tree is
`a732e30e42d0a84b366e8bdb8e8e7a993df43fb9` and the incorporated
chess backend tree is `193413bc24472ec97184d05c49efa98117f7dc6b`.
Later Stage 5 commits add tests and evidence. Run the full suites
from the reviewed Stage 5 checkout, which includes the updated
expectations for optional `bestmove` suffixes. Its production source
and rebuilt executable match the playing freeze.

| Artifact | SHA-256 |
| --- | --- |
| Darwin ARM64 engine | `20b950cb52a12376799162af1b05242a597d47c69f2cd91304166fa1a068932b` |
| Linux ARM64 cross-build | `07e36c3fe255b4c1c36704799967da72cafccc39db2486bc864e00c3d5ed521b` |
| Qualified Darwin ARM64 runner | `4b873764d1536963031fc17094fb2afd57c044aacf455d1f1a56e8e1556b4853` |

Native and Linux ARM64 clean-source rebuilds reproduced the tested
bytes. The toolchain is Go 1.25.0 on Darwin ARM64. From a clean source
export of the stated commit, build the engine as follows.

```sh
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o pandafish-darwin-arm64 .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -o pandafish-linux-arm64 .
```

Build the runner separately from
`42a03a6da2531107ca3f3cde72e05b3e22733491` using the native build
flags and `./tools/benchmark`. The original v1.0 reference uses
`27a34937c2aaee23d6e22bf60cee9b0075c16ad6`.
[Entry and reference hashes](ENTRY.md)

The candidate retains search-local quiet cutoff history, guarded
late-move reductions, equal-depth history-qualified TT reuse,
bounded quiescence and contextual tapered evaluation. It advertises
`Pandafish v2.0-rc1` and `Ponder` with default `false`. It uses one
search worker, a fixed 65,536-entry TT and a board-ordering hints table.
The strict tournament profile uses `GOMAXPROCS=1` and pondering off.
The experimental null probe and root scouts remain outside this tree.
[Pondering qualification](PONDER.md) · [Strength decisions](STRENGTH.md)

The exact native candidate passed
[integrated prequalification](INTEGRATED.md) on the reserved
development schedule.
Native Linux ARM64 and Windows runtime validation remain pending.
[Six-target build receipts](closed-checks/builds.txt)
