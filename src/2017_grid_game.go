package main

import "math"

func gridGame(grid [][]int) int {
	n := len(grid[0])
	top, bottom := make([]int, n+1), make([]int, n+1)
	for i := range n {
		top[i+1] = top[i] + grid[0][i]
		bottom[i+1] = bottom[i] + grid[1][i]
	}
	best := math.MaxInt
	for i := range n {
		best = min(best, max(top[n]-top[i+1], bottom[i]))
	}
	return best
}
