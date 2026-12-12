package main

import (
	"math"
	"slices"
)

func minPathSum(grid [][]int) int {
	n := len(grid[0])
	below := make([]int, n)
	for j := range n - 1 {
		below[j] = math.MaxInt
	}
	for _, row := range slices.Backward(grid) {
		dp := make([]int, n+1)
		dp[n] = math.MaxInt
		for j := n - 1; j >= 0; j-- {
			dp[j] = row[j] + min(dp[j+1], below[j])
		}
		below = dp
	}
	return below[0]
}
