package main

func isMatch(s, p string) bool {
	dp := make([][]bool, len(s)+1)
	for i := range dp {
		dp[i] = make([]bool, len(p)+1)
	}
	dp[len(s)][len(p)] = true
	for i := len(s); i >= 0; i-- {
		for j := len(p) - 1; j >= 0; j-- {
			if p[j] == '*' {
				dp[i][j] = dp[i][j+1] || i < len(s) && dp[i+1][j]
			} else {
				dp[i][j] = i < len(s) && (s[i] == p[j] || p[j] == '?') && dp[i+1][j+1]
			}
		}
	}
	return dp[0][0]
}
