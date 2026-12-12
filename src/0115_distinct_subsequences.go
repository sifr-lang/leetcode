package main

func numDistinct(s, t string) int {
	dp := map[[2]int]int{}
	for i := 0; i <= len(s); i++ {
		dp[[2]int{i, len(t)}] = 1
	}
	for i := len(s) - 1; i >= 0; i-- {
		for j := len(t) - 1; j >= 0; j-- {
			count := dp[[2]int{i + 1, j}]
			if s[i] == t[j] {
				count += dp[[2]int{i + 1, j + 1}]
			}
			dp[[2]int{i, j}] = count
		}
	}
	return dp[[2]int{}]
}
