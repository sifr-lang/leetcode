package main

import "strings"

func findMaxForm(strs []string, m, n int) int {
	dp := map[[2]int]int{}
	for _, s := range strs {
		zeros := strings.Count(s, "0")
		ones := len(s) - zeros
		for i := m; i >= zeros; i-- {
			for j := n; j >= ones; j-- {
				key := [2]int{i, j}
				dp[key] = max(dp[key], 1+dp[[2]int{i - zeros, j - ones}])
			}
		}
	}
	return dp[[2]int{m, n}]
}
