# Stage 6 resource accounting

The accepted Stage 5 cumulative ledger debited 10.643386 CPU-hours,
6.161747 occupied benchmark host-hours and 3,658 charged starts.
The original Stage 6 closing ledger remains the checkpoint before the
deployment runtime continuation.
[Stage 5 cumulative ledger](../v2-stage-5/cumulative-ledger.json)
· [Stage 6 prior closing ledger](closing/ledger.json)

| Scope | Aggregate CPU-hours | Occupied benchmark host-hours | Charged starts |
| --- | ---: | ---: | ---: |
| Stage 6 held-out campaign and replay | 2.895 | 1.595 | 777 |
| Stage 6 original runtime and closing checks | 1.446 | 1.202 | 223 |
| Stage 6 continuation and release checks | 0.674 | 0.628 | 110 |
| **Stage 6 total** | **5.014** | **3.426** | **1,110** |
| Stage 6 authorization | 12.000 | 6.000 | 1,200 |
| **Project cumulative** | **15.658** | **9.588** | **4,768** |
| Original project authorization | 58.000 | 30.000 | 5,712 |

The 393 competitive charges include six interrupted attempts and three
finished superseded attempts. Twelve starts were replacements. All 384
counted games were independently replayed and the ledger charges each
replay separately. The 333 Stage 6 fixture charges comprise 223 from the
original runtime and closing work and 110 from the continuation. No final
opening entered a continuation fixture or a second match.

The prospective transfer moved 4 CPU-hours, 2 occupied host-hours and
150 starts from the unused campaign capacity. The completed campaign
used 777 of its remaining 810 starts. Runtime and closing work used
333 of its revised 390 starts, about 2.119 of 7 CPU-hours and about 1.831 of
3.5 host-hours.
[Prospective transfer](RUNTIME_CONTINUATION.md#prospective-resource-transfer)

The continuation charges 9 matrix engine starts, 5 soak and short-latency
engine starts, 25 clock and oracle charges, 5 parity and native smoke
engine starts, 18 offline-client, engine and oracle checks and 48
conservative both-module regression fixtures. The clock charges include
the first eight prefixes, their four corrected controls, independent
checks for all twelve attempts and one stand-alone terminal check.

The 30 continuation timer receipts total 2,365.24 CPU-seconds. The 60
CPU-second allowance covers untimed host observation, independent terminal
inspection, source comparisons, accounting and closing evidence work.
The 2,262 occupied benchmark seconds include the matrix, full soak,
both clock attempts, short latency, deployment and release parity,
both pinned client runs, native archive smoke and 30 seconds of setup,
rounded upward. Build and test time outside the controlled benchmark
lanes contributes to aggregate CPU consumption. Stack the two Stage 6
ledgers once and add the accepted Stage 5 cumulative total.

To recompute the continuation, use the captured timer set in
`tmp/v2-stage-6/continuation-accounting`. The tracked matrix, deployment
and release verification directories contain the underlying fixture
receipts. The command preserves all original checkpoints.

```sh
go run tools/research/validation/v2-stage-4/ledger.go \
  -dir tmp/v2-stage-6/continuation-accounting \
  -fixtures 110 -cpu-allowance 60 -host-allowance 2262
```

[Continuation ledger](continuation-ledger.json)
· [Final Stage 6 and cumulative project ledger](final-cumulative-ledger.json)
