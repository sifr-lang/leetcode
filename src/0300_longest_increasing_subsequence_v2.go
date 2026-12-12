package main

func lengthOfLIS(nums []int) int {
	dp := make([]int, len(nums))
	best := 0
	for i, v := range nums {
		dp[i] = 1
		for j, x := range nums[:i] {
			if x < v {
				dp[i] = max(dp[i], dp[j]+1)
			}
		}
		best = max(best, dp[i])
	}
	return best
}
