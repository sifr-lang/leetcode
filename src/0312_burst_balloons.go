package main

func maxCoins(nums []int) int {
	values := append(append([]int{1}, nums...), 1)
	dp := map[[2]int]int{}
	// Choose the last balloon to burst in each open interval.
	for width := 2; width < len(values); width++ {
		for l := 0; l+width < len(values); l++ {
			r := l + width
			key := [2]int{l, r}
			for i := l + 1; i < r; i++ {
				coins := values[l]*values[i]*values[r] + dp[[2]int{l, i}] + dp[[2]int{i, r}]
				dp[key] = max(dp[key], coins)
			}
		}
	}
	return dp[[2]int{0, len(values) - 1}]
}
