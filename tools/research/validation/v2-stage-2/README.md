# Stage 2 evidence ledger

Stage 2 starts at `b4cd8fd5fe733df5491446079623c015e08a9f10`.
GitHub PR #44 reported MERGED at that commit and the remote `main` ref matched.
The approved Stage 1 document tree is an ancestor of the Stage 2 branch.

## Frozen v1.0

| Artifact | Identity |
| --- | --- |
| Annotated tag object | `97b33df657797febad348bce29e648d8d65c2c8a` |
| Peeled source commit | `27a34937c2aaee23d6e22bf60cee9b0075c16ad6` |
| Source tree | `b1b48f472558fa5c929febc2004f67529d124ca1` |
| Local chess tree | `4e037813015054389d5e305d063d923cd92822a3` |
| macOS ARM64 archive SHA-256 | `748186191f256b98a7e85d88a1aadbdcc661f8752b64b4a307ead61dfc6f281b` |
| Build manifest SHA-256 | `4d6284f948dcc76f4392e10b64649c7102a42be468aad0b08f0ae973ca885a62` |
| SHA256SUMS SHA-256 | `01c1ac34fb7b700f16bff9f36e1211f54e9a5773d6f338155f23e2493585f485` |
| Published and rebuilt binary SHA-256 | `085346c77e8d4e0040a9002e4182714a9ff3cab950b6ed4e88b654ffa01624e3` |

The GitHub asset digests matched SHA256SUMS. All 87 source hashes and both
license hashes listed in the build manifest matched the tagged export.
A clean Go 1.25.0 ARM64 build with CGO disabled, `-trimpath` and
`-buildvcs=false` produced a byte-identical 3,796,050-byte executable.
GitHub hosts the original archive. The independently rebuilt binary is under
`tmp/v2-stage-2/` locally. [Published assets](https://github.com/philyawj/Pandafish/releases/tag/v1.0)

Seven bounded UCI cases cover startpos, played history, repetition context,
castling, a forced en passant root, stalemate and checkmate. The evidence
records completed depth, score kind and value, nodes, best move and PV where
available. The post-change comparison additionally checks the UCI handshake,
held legacy ponder and one bestmove after ponderhit.
[Published/rebuild signatures](v1.0-signatures.json) ·
[Stage 2 parity](fixed-depth-parity.json)

## Correctness and functional evidence

Stockfish 19, Apple Silicon clang 21 build, binary SHA-256
`dc2f18c34ae962dff591b66147d220ec06e61d756b93d8a4f5e04fd8e55c251f`,
independently verified seven rules positions. The initial position gives
197,281 nodes at depth four and the castling, check-evasion and promotion
positions give 97,862, 2,812 and 9,467 nodes at depth three. The oracle
canonicalizes the pinned en passant FEN to no capture and finds six legal
moves. The local game reproduced a missed threefold after two king cycles.
Legal en passant continued to distinguish repetition positions. The
correction preserves the Polyglot hash and normalizes the en passant
component only for repetition keys and game claims.

The first historical exclusion run panicked while expanding a move-free PGN.
The scanner sliced an empty list of split games. The regression covers
move-free PGN expansion and the corrected audit includes these records.

The clock fixtures cover a move one nanosecond before expiry, exact expiry,
late receipt, stalled pipe writes, malformed and truncated bestmove lines,
illegal moves and process exits. The interrupted pair fixture preserves all
attempts, repeats both colors after the recorded cancellation and reopens
against the original budgets. A separate run carries forward a genuine
engine loss. An unaccounted result blocks retries and charges its full
resource reservation. Stockfish independently replays and the Go audit
reconstructs clocks and validates the PGN for the completed mate fixture.

## Opening capacity and experimental accounting

The 16-ply Stockfish CC0 source defined 866 four-ply keys, 119 transposition
components and 107 eligible components after the tracked historical audit.
The initial calibration cohort contains eight development-only families
excluded from subsequent allocations. The 8-ply version retained 133
families, and its 4-ply truncation retained 479. The pinned Lichess source
retained 51 at 8 plies. The selected Stockfish `2moves_v2` archive produced
4,451 eligible families under the fixed first-move filters. The Go
allocator reserved 752 public cohort histories and a disjoint 192-family
encrypted final schedule. The independent oracle validated all 944
starting histories before the freeze.
[Stockfish source](https://github.com/official-stockfish/books/tree/37751b08db745aa02babfa74056dd1168b9da803) ·
[16-ply audit](stockfish-16.json) · [8-ply audit](stockfish-8.json) ·
[4-ply audit](stockfish-4.json) · [Lichess audit](lichess-8.json) ·
[Selected allocation](openings/opening-audit.json)

The audit replays tracked PGNs and known benchmark opening histories and
checks tracked JSON for startpos histories and four-field or full FEN
positions. External-only and unrecorded historical positions remain a
provenance limitation. Coverage of files outside the documented tracked
patterns is unverified.

| Job | CPU seconds | Occupied benchmark seconds | Engine game starts |
| --- | ---: | ---: | ---: |
| First opening audit, failed PGN expansion | 0.90 | 0 | 0 |
| Stockfish 16-ply source, complete | 147.12 | 0 | 0 |
| Stockfish 8-ply source | 147.47 | 0 | 0 |
| Lichess 8-ply source | 143.75 | 0 | 0 |
| Stockfish 4-ply truncation | 147.86 | 0 | 0 |
| Stockfish two-move source, unrestricted audit | 145.86 | 0 | 0 |
| Selected allocation, independent ancestry replay and encryption | 143.71 | 0 | 0 |
| Native 3+2 functional, stopped by undersized watchdog | 4.48 | 5.50 | 1 |
| Native 1+0.05 functional pair and independent replay | 0.45 | 1.10 | 2 |
| Native 3+2 functional pair and independent replay | 15.22 | 17.00 | 2 |
| **Measured subtotal** | **896.82 (0.2491 hours)** | **23.60 (0.0066 hours)** | **5** |

Native functional wall and CPU include outer invocation and replay. Routine
normal, race, vet and build checks are outside the measured subtotal.
The budget charges 0.30 CPU-hours and 0.01 benchmark host-hours after
rounding up for the bounded rule, statistics, protocol and fixed-work
validation. It also charges 200 conservative fixture starts across the
repeated Go test and recovery runs, for 205 total starts charged and
307 remaining. The fixture allowance includes recorded attempts that
ended before both test peers launched.

The native 1+0.05 and 3+2 checks each completed both colors and replayed
their clocks without faults. They exercised a mate in one from the same
three-ply history. The original run directories, including the exact
manifests, remain under `tmp/v2-stage-2/`. This evidence directory retains
public manifest copies with the local host name omitted and keeps the
original manifest digests, start records, traces, results and replay
reports. Background Pandamizu and Fishtest workloads were active during
the host observations. No controlled clock pilot or final holdout game
started. [Native functional evidence](native-functional)

The fixed-N pair interval matched both published Pandatran reference bins.
Across 512 simulations for each distribution and sample size, the observed
coverage ranged from 479/512 to 512/512. False promotions in null cases
ranged from zero to 11/512. The simulations cover the declared
distributions and do not establish coverage for every discrete law or
for correlated opening families. [Simulation evidence](pair-statistics.txt) ·
[Published bins](https://github.com/philyawj/Pandatran/blob/9e7c4e976be2e3f3ba96eb03fcf416cc13f181b1/benchmarks/CONFIRMATION.md)
