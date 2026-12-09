# Stage 4B frozen entry

The verified remote main and merged PR #47 agree on commit
`9d569796010e3b19b243746521403bf8c4850af9`. Its first-parent history
contains merged PRs #44–#46. The new branch starts at that commit.
[Merged Stage 4 PR](https://github.com/philyawj/Pandafish/pull/47) ·
[Exact authorization](../../../../PROMPTS.md#pandafish-v20--stage-4b-extended-autonomous-competitive-research-and-development)

Clean Darwin ARM64 builds use Go 1.25.0 with
`CGO_ENABLED=0 go build -trimpath -buildvcs=false`.

| Artifact | Source | SHA-256 |
| --- | --- | --- |
| Stage 4 entry engine | PR #47 rebuild reproduces Stage 2 | `1ec9c9d3d648f80d57e150ab11abdd51843091e89588c052e1e85099c0422725` |
| Qualified native runner | PR #47 rebuild reproduces Stage 2 | `4b873764d1536963031fc17094fb2afd57c044aacf455d1f1a56e8e1556b4853` |
| Original v1.0 | `27a34937c2aaee23d6e22bf60cee9b0075c16ad6` | `085346c77e8d4e0040a9002e4182714a9ff3cab950b6ed4e88b654ffa01624e3` |
| Stockfish 19 replay and diagnostic oracle | Existing pinned Homebrew artifact | `dc2f18c34ae962dff591b66147d220ec06e61d756b93d8a4f5e04fd8e55c251f` |

The first native profile uses the original Stage 3 cold workload. The
benchmark averaged 11.81 ms, 3,340,902 bytes and 3,476 allocations per
root. A fresh TT accounts for 93.8% of allocated bytes. The normal game
worker reuses its TT, so these cold bytes cannot be projected onto each
match move. Move generation accounted for 26.8% cumulative CPU samples,
static score for 7.0%, and ordinary attack classification for 7.8%.
Saving nodes and improving the information in evaluated nodes have
larger plausible strength impact than shrinking the repetition map alone.
[CPU profile](entry-cpu-top.txt) · [Allocation profile](entry-heap-top.txt) ·
[Measurement receipt](entry-profile.txt) · [Host preflight](entry-host.txt)

The frozen historical warm input holds 1,145 decision points across
20 already consumed games. It is a diagnostic input for fixed-depth
tree changes. Competitive samples use the prospective independent
allocations. Stage 5 allocations are reserved and the final schedule
stays sealed.
[Historical input identity](../v2-stage-3/opportunity/entry.json) ·
[Stage protocol](PLAN.md)
