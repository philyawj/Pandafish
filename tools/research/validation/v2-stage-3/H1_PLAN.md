# H1 · Restore repetition state from the pushed frame

Preregistered against the Stage 2 engine at merged main
`42a03a6da2531107ca3f3cde72e05b3e22733491`, binary SHA-256
`1ec9c9d3d648f80d57e150ab11abdd51843091e89588c052e1e85099c0422725`.

Every nonterminal main and quiescence node currently pushes a normalized
repetition key and recomputes it on the way out. The pop also looks up the
count again and recomputes both fingerprint tokens. The Stage 2 opportunity
workload completes 43,544,460 nodes across 1,145 warm roots. This puts the
balanced history operations on a frequent path. The change saves one hash
query, map lookup and two token evaluations per balanced scope. Retain the
pre-push count and fingerprint in a local frame and restore both on exit.
This hypothesis leaves map representation, TT identity, draw keys, search
windows, move order and clock polling intact. It supersedes no historical
gate.

The search path is strictly nested even across PVS re-search and the
irreversible-child reset. Test repeated keys, an empty map after unwind,
legal and pinned EP, warm TT contexts, irreversible child restoration,
mate/draw precedence and early cancellation. Require exact depth, score,
selected move and nodes on all 1,145 warm roots and on the 18 entry probes
at depths four and five. Require the available native UCI PV and ordinary
and legacy-ponder transcript to match the frozen parent. Both Go modules'
normal/race/vet checks, the pinned independent rules vectors, runner replay
fixture and pure-Go native and Linux ARM64 builds must pass.

Run three alternating parent/candidate warm batches under the controlled
entry conditions, using the existing `warm-plan` and `warm-report` exact
gate on depth five. Require at least 5% median search elapsed saving, all
three batch ratios below one, and the median saving at least 1.5 times the
relative range of the three unprofiled entry benchmark times. The relative
range is `(maximum - minimum) / median`. For the cold depth-four allocation
benchmark, require candidate median bytes and allocations per operation
each at most 101% of the parent and report max resident-set size for the
same fixed-iteration workload. A candidate peak RSS increase above 2 MiB
requires a repeatable explanation within the same evidence before it can
qualify. Any materially contaminated timing batch makes the timing result
inconclusive. A clean retry after documented infrastructure contamination
may use only the same fixed plan and debit the interrupted batch.

Archive the source revision, binary hashes, all parity signatures, allocation
observations and three timing pairs. A parity failure or missed performance
criterion retains Stage 2. This is an exact-work trial with zero competitive
starts and no strength claim. Cap hypothesis work at 0.75 local CPU-hours
and 0.50 occupied benchmark host-hours including one bounded recovery if
needed. Charge routine fixture starts to the stage ledger.
