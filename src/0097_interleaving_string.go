package main

func isInterleave(a, b, c string) bool {
	if len(a)+len(b) != len(c) {
		return false
	}
	dp := make([][]bool, len(a)+1)
	for i := range dp {
		dp[i] = make([]bool, len(b)+1)
	}
	dp[len(a)][len(b)] = true
	for i := len(a); i >= 0; i-- {
		for j := len(b); j >= 0; j-- {
			if i < len(a) && a[i] == c[i+j] && dp[i+1][j] || j < len(b) && b[j] == c[i+j] && dp[i][j+1] {
				dp[i][j] = true
			}
		}
	}
	return dp[0][0]
}
