# H1 development diagnostics

All 1,145 historical roots completed depth five in each warm batch. Each
actor repeated its moves, scores and node counts in all three trials. The
candidate changed 960 root records (moves, scores or nodes) and used 1.343%
more nodes. Warm elapsed rose by a median 2.235% and median normalized NPS
fell 0.872%, inside the preregistered 15% cost boundary. Static evaluation
medians were 50.77 and 53.98 ns, respectively, with zero bytes and zero
allocations per call. These are black-box evaluator costs on the historical
FENs, not inference from equal-time clock results.
[Warm report](h1-warm/report.json) · [Microbenchmark records](h1-performance)

Of 1,145 historical roots, 427 had a nonzero net delta (37.29%). By phase
band, 270/393, 105/257 and 52/495 were active. The mean absolute delta among
active roots was 25.32, 14.21 and 6.52 cp respectively. Much of the net
effect falls in endgames. The largest observed delta was 104 cp in the
lowest phase band, potentially from multiple passers. Matched synthetic
positions differentiate an advanced clear corridor (20 cp at phase 0) from
an equally advanced pawn with an opposing passer candidate on either
adjacent or same file. The mirrored ranks match with opposite signs.
The explicit blocked-path probe retains a geometric term, with search
responsible for blocked conversion.
[Activation](h1-build-activation.txt) · [Mailbox and mirror tests](h1-mirror.txt)

Pinned Stockfish 19 at 100,000 nodes found draws for the matched corridor
controls after searching, including the clear-corridor case with an
available defending king. At 100 ms the actors chose the same moves on
the nine legal controls, both with 2.444 cp mean thresholded loss, no
new losing mates and no overruns. Shallow score differentiation is
established. The control outcome and tactical neutral results do not
establish better play. The first diagnostic submitted a White-to-move FEN
with a black king already attacked by the white pawn. Stockfish refused
it and exited. The failed probe is retained. A second input moves the
black king from f7 to g7 in that control, with no candidate or procedure
change. The match evidence will decide eligibility.
[First diagnostic](h1-reference) · [Corrected inputs](h1-controls-legal.json) ·
[Completed diagnostic](h1-reference-legal)
