package main

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestPairIntervals(t *testing.T) {
	// Two draws from an empirical distribution that pays 0 or 4 equally:
	// sums 0, 4 and 8 have masses 1/4, 1/2 and 1/4.
	lower, upper := percentileEndpoints([]float64{.25, 0, 0, 0, .5, 0, 0, 0, .25})
	if lower != 0 || upper != 8 {
		t.Fatalf("endpoints %d %d", lower, upper)
	}
	s := summarizePairs([5]int{0, 0, 8})
	if s.Interval != "Hoeffding" || s.Score != .5 || s.SD != 0 ||
		s.Lower != .5-math.Sqrt(math.Log(40)/16) || s.Upper != .5+math.Sqrt(math.Log(40)/16) {
		t.Fatalf("sparse case %+v", s)
	}
	for _, tc := range []struct {
		bins                 [5]int
		n, points, low, high int
	}{
		// Published Pandatran cp10 reversed-color bins against v1.0.
		{[5]int{0, 5, 16, 12, 31}, 64, 197, 181, 213},
		{[5]int{0, 0, 6, 12, 22}, 40, 136, 127, 145},
	} {
		s := summarizePairs(tc.bins)
		scale := float64(4 * tc.n)
		if s.Pairs != tc.n || s.Score != float64(tc.points)/scale ||
			s.Lower != float64(tc.low)/scale || s.Upper != float64(tc.high)/scale {
			t.Fatalf("published comparison bins %v: %+v", tc.bins, s)
		}
	}
}

// Fixed seeds and 512 synthetic samples per case. A minimum 90% coverage
// floor and a maximum 5% false promotion rate allow for simulation noise.
func TestPairIntervalSimulation(t *testing.T) {
	distributions := [][5]float64{{.2, .2, .2, .2, .2}, {0, .01, .98, .01, 0},
		{.2, 0, .6, 0, .2}, {.25, 0, 0, .75, 0}, {.2, .1, .1, .1, .5}, {0, .08, .895, 0, .025}}
	for _, n := range []int{128, 192} {
		for k, p := range distributions {
			rng := rand.New(rand.NewPCG(uint64(n), uint64(k)))
			mu := 0.0
			for i, chance := range p {
				mu += float64(i) / 4 * chance
			}
			var covers, promotions int
			cache := make(map[[5]int]pairStatistics)
			for range 512 {
				var bins [5]int
				for range n {
					u := rng.Float64()
					for i, chance := range p {
						u -= chance
						if u < 0 || i == 4 {
							bins[i]++
							break
						}
					}
				}
				s, known := cache[bins]
				if !known {
					s = summarizePairs(bins)
					cache[bins] = s
				}
				if s.Lower <= mu && mu <= s.Upper {
					covers++
				}
				if s.Lower > .5 && s.Score >= .55 {
					promotions++
				}
			}
			t.Logf("n=%d p=%v mean=%.4f coverage=%d/512 promotions=%d/512", n, p, mu, covers, promotions)
			if covers < 461 || mu <= .5 && promotions > 25 {
				t.Error("interval failed simulation tolerance")
			}
		}
		// Half the families use a more decisive distribution. Both halves
		// have mean 0.5 and are sampled independently.
		rng := rand.New(rand.NewPCG(uint64(n), 791))
		covers, promotions := 0, 0
		for range 512 {
			var bins [5]int
			for i := range n {
				if rng.Float64() < .5 {
					bins[2]++
				} else if i%2 == 0 {
					bins[4*rng.IntN(2)]++
				} else {
					bins[1+2*rng.IntN(2)]++
				}
			}
			s := summarizePairs(bins)
			if s.Lower <= .5 && s.Upper >= .5 {
				covers++
			}
			if s.Lower > .5 && s.Score >= .55 {
				promotions++
			}
		}
		t.Logf("n=%d heterogeneous null coverage=%d/512 promotions=%d/512", n, covers, promotions)
		if covers < 461 || promotions > 25 {
			t.Error("heterogeneous simulation failed tolerance")
		}
	}
}
