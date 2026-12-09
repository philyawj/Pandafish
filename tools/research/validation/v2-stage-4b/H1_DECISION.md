# H1 development decision

History-ordered reductions qualify for provisional integration. H1
scored 30 wins, 14 draws and 20 losses against the entry engine at
5+0.05, or **57.81%** over 32 paired opening families. The pair counts
are 3/4/11/8/6 and the paired 95% interval is 47.66%–67.97%. Every
game independently replayed. There were no faults, exclusions or
forced exits. The smallest clock margin was 582.86 ms and peak sampled
RSS was 17,616 KiB, with complete coverage. The stage protocol admits
the candidate to the development pool. The interval includes 50%.
[Frozen plan](h1-screen-plan.json) · [Canonical match records](h1-screen)

The match used 731.07 CPU-seconds and 472.85 occupied host-seconds.
The independent audits used 1.77 CPU-seconds, 1.61 host-seconds and
64 conservative replay starts. The total game charge is 128 starts.
New starts used only Stage 3 rows 1–32.
[Game receipt](h1-match.txt) · [First replay](h1-slot-1-replay-time.txt) ·
[Second replay](h1-slot-2-replay-time.txt)

Source `724dca1c5b1108a2d5a1b15cbd0bcc2747c3d02d` builds native SHA-256
`0e39d8bb08219966eee19362af8e979543cf3cd05f6c64db6121880a909e8860`.
Focused UCI, terminal, cancellation, history and cache checks passed.
The matched depth-five warm batch saved 6.41% of nodes but only
1.74% of search time, with 26 different moves in 1,145 positions.
The gap suggests sorting and changed node mix cost some of the
nominal work savings. This is a plausible search component for a
provisional stack if the complementary candidate earns its screen.
[Comparative analysis](RESEARCH.md) · [Warm receipt](h1-warm.txt)
