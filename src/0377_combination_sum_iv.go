package main

func combinationSum4(nums []int, target int) int {
	dp := map[int]int{0: 1}
	for total := 1; total <= target; total++ {
		for _, x := range nums {
			dp[total] += dp[total-x]
		}
	}
	return dp[target]
}
