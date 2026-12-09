package chess

// EvaluationAttacks returns geometric attacks through the board's current
// occupancy. The first blocker is included. Legality and pins are separate.
func (b *Board) EvaluationAttacks(from Square, kind PieceType) uint64 {
	switch kind {
	case Queen:
		return uint64(hvAttack(^b.emptySqs, from) | diaAttack(^b.emptySqs, from))
	case Rook:
		return uint64(hvAttack(^b.emptySqs, from))
	case Bishop:
		return uint64(diaAttack(^b.emptySqs, from))
	case Knight:
		return uint64(bbKnightMoves[from])
	default:
		return 0
	}
}
