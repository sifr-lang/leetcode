package main

import "math"

func longestIncreasingPath(matrix [][]int) int {
	memo := map[[2]int]int{}
	var visit func(int, int, int) int
	visit = func(i, j, prev int) int {
		if i < 0 || i >= len(matrix) || j < 0 || j >= len(matrix[i]) || matrix[i][j] <= prev {
			return 0
		}
		key := [2]int{i, j}
		if length := memo[key]; length > 0 {
			return length
		}
		x := matrix[i][j]
		memo[key] = 1 + max(visit(i+1, j, x), visit(i-1, j, x), visit(i, j+1, x), visit(i, j-1, x))
		return memo[key]
	}
	best := 0
	for i, row := range matrix {
		for j := range row {
			best = max(best, visit(i, j, math.MinInt))
		}
	}
	return best
}
