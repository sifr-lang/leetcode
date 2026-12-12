package main

func uniquePathsWithObstacles(grid [][]int) int {
	dp := make([]int, len(grid[0])+1)
	dp[1] = 1
	for _, row := range grid {
		for j, x := range row {
			if x == 1 {
				dp[j+1] = 0
			} else {
				dp[j+1] += dp[j]
			}
		}
	}
	return dp[len(dp)-1]
}
