package main

import "math"

func minFallingPathSum(matrix [][]int) int {
	memo := map[[2]int]int{}
	var path func(int, int) int
	path = func(i, j int) int {
		if j < 0 || j >= len(matrix[0]) {
			return math.MaxInt
		}
		if i == len(matrix)-1 {
			return matrix[i][j]
		}
		key := [2]int{i, j}
		if v, ok := memo[key]; ok {
			return v
		}
		memo[key] = matrix[i][j] + min(path(i+1, j-1), path(i+1, j), path(i+1, j+1))
		return memo[key]
	}
	best := math.MaxInt
	for j := range matrix[0] {
		best = min(best, path(0, j))
	}
	return best
}
