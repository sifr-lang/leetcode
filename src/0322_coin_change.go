package main

func coinChange(coins []int, amount int) int {
	dp := make([]int, amount+1)
	for a := 1; a <= amount; a++ {
		dp[a] = amount + 1
		for _, coin := range coins {
			if coin <= a {
				dp[a] = min(dp[a], 1+dp[a-coin])
			}
		}
	}
	if dp[amount] > amount {
		return -1
	}
	return dp[amount]
}
