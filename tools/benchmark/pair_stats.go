package main

import "math"

type pairStatistics struct {
	Bins     [5]int  `json:"bins"`
	Pairs    int     `json:"pairs"`
	Score    float64 `json:"score"`
	SD       float64 `json:"sample_sd"`
	Lower    float64 `json:"lower_95"`
	Upper    float64 `json:"upper_95"`
	Interval string  `json:"interval"`
}

func summarizePairs(bins [5]int) pairStatistics {
	s := pairStatistics{Bins: bins}
	mode, points, squares := 0, 0, 0
	for score, count := range bins {
		s.Pairs += count
		points += score * count
		squares += score * score * count
		mode = max(mode, count)
	}
	if s.Pairs == 0 {
		return s
	}
	n := float64(s.Pairs)
	s.Score = float64(points) / (4 * n)
	if s.Pairs > 1 {
		s.SD = math.Sqrt(max(0, float64(squares)-float64(points)*float64(points)/n) / (16 * (n - 1)))
	}
	if s.Pairs-mode < 10 {
		s.Interval = "Hoeffding"
		radius := math.Sqrt(math.Log(40) / (2 * n))
		s.Lower, s.Upper = max(0, s.Score-radius), min(1, s.Score+radius)
		return s
	}

	s.Interval = "exact pair percentile"
	p := [5]float64{}
	for bin := range bins {
		p[bin] = float64(bins[bin]) / n
	}
	current, next := make([]float64, 4*s.Pairs+1), make([]float64, 4*s.Pairs+1)
	current[0] = 1
	for i := range s.Pairs {
		clear(next[:4*(i+1)+1])
		for points, mass := range current[:4*i+1] {
			for score, chance := range p {
				next[points+score] += mass * chance
			}
		}
		current, next = next, current
	}
	lower, upper := percentileEndpoints(current)
	s.Lower, s.Upper = float64(lower)/(4*n), float64(upper)/(4*n)
	return s
}

func percentileEndpoints(distribution []float64) (lower, upper int) {
	lower, upper = -1, len(distribution)-1
	cumulative := 0.0
	for points, mass := range distribution {
		cumulative += mass
		if lower < 0 && cumulative >= .025 {
			lower = points
		}
		if cumulative >= .975 {
			upper = points
			break
		}
	}
	return lower, upper
}

func gameHalfPoints(result string, candidateWhite bool) int {
	if result == "1/2-1/2" {
		return 1
	}
	if (result == "1-0") == candidateWhite {
		return 2
	}
	return 0
}
