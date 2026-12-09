# H6 exact-work decision

The traversal fusion reproduced every move, score, completed depth and
node count across three alternating 1,145-root pairs against H2.
Both versions searched 44,868,763 nodes per pair. The three candidate
to reference time ratios were 0.95432, 0.95462 and 0.95209. Median
search-time savings were **4.57%**, below the prospective 5% gate.
H5 uses the unchanged H2 evaluator. Archive the traversal fusion
and its parity evidence for later research.
[Controlled result](h6-controlled-report.json) · [Performance receipts](h6-performance)

The controlled batch used 153.95 occupied host-seconds and 153.93
CPU-seconds across its six measured arms. Go 1.25.0 Darwin ARM64
produced source `054e21d00d7ce2198d7fe38c427da5f51fa36818` at
SHA-256 `af5ce423622bd34c69bcee3497d17622c628b23cb587ef22fcc0b81b32e391ff`.
Geometry, phase and evaluation tests passed. No competitive starts
were needed for this exact-work finding.
[Build identities](h6-identities.txt) · [Checks](h6-focused.txt) ·
[Host preflight](h6-host-before.txt)
