package main

import "math"

func minCostConnectPoints(points [][]int) int {
	seen := make([]bool, len(points))
	dist := make([]int, len(points))
	for i := 1; i < len(points); i++ {
		dist[i] = math.MaxInt
	}
	total := 0
	for range points {
		next := -1
		for i, d := range dist {
			if !seen[i] && (next < 0 || d < dist[next]) {
				next = i
			}
		}
		seen[next] = true
		total += dist[next]
		p := points[next]
		for i, q := range points {
			if !seen[i] {
				dist[i] = min(dist[i], abs(p[0]-q[0])+abs(p[1]-q[1]))
			}
		}
	}
	return total
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
