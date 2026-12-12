package main

import "math"

func maxPoints(points [][]int) int {
	best := 1
	for i, p := range points {
		counts := map[int]int{}
		for _, q := range points[i+1:] {
			slope := math.MaxInt32
			if dx := q[0] - p[0]; dx != 0 {
				slope = int(float64(q[1]-p[1]) / float64(dx) * 100000)
			}
			counts[slope]++
			best = max(best, counts[slope]+1)
		}
	}
	return best
}
