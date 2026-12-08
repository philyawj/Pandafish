package main

import "math/bits"

const (
	evalFileA uint64 = 0x8080808080808080
	evalFileH uint64 = 0x0101010101010101
)

var passerMiddle = [8]int{0, 0, 0, 4, 8, 16, 28, 0}
var passerEnding = [8]int{0, 0, 4, 10, 20, 36, 60, 0}

// Adjacent files on the same ranks, without edge wrap.
func neighboringFiles(mask uint64) uint64 {
	return (mask&^evalFileA)<<1 | (mask&^evalFileH)>>1
}

// Ranks strictly south and north, respectively, of the supplied squares.
func southOf(mask uint64) uint64 {
	mask <<= 8
	mask |= mask << 8
	mask |= mask << 16
	return mask | mask<<32
}

func northOf(mask uint64) uint64 {
	mask >>= 8
	mask |= mask >> 8
	mask |= mask >> 16
	return mask | mask>>32
}

func passedPawnScore(white, black uint64, phase int) int {
	whitePassed := white &^ southOf(white|black|neighboringFiles(black))
	blackPassed := black &^ northOf(black|white|neighboringFiles(white))
	middle, ending := 0, 0
	for whitePassed != 0 {
		index := bits.TrailingZeros64(whitePassed)
		whitePassed &= whitePassed - 1
		rank := 7 - index/8
		middle += passerMiddle[rank]
		ending += passerEnding[rank]
	}
	for blackPassed != 0 {
		index := bits.TrailingZeros64(blackPassed)
		blackPassed &= blackPassed - 1
		rank := index / 8
		middle -= passerMiddle[rank]
		ending -= passerEnding[rank]
	}
	return (middle*phase + ending*(24-phase)) / 24
}
