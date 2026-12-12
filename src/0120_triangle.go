package main

import "slices"

func minimumTotal(triangle [][]int) int {
	dp := slices.Clone(triangle[len(triangle)-1])
	for i := len(triangle) - 2; i >= 0; i-- {
		for j := 0; j <= i; j++ {
			dp[j] = triangle[i][j] + min(dp[j], dp[j+1])
		}
	}
	return dp[0]
}
