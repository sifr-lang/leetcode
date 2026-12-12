package main

func numDecodings(s string) int {
	memo := make([]int, len(s))
	for i := range memo {
		memo[i] = -1
	}
	var ways func(int) int
	ways = func(i int) int {
		if i == len(s) {
			return 1
		}
		if s[i] == '0' {
			return 0
		}
		if memo[i] >= 0 {
			return memo[i]
		}
		memo[i] = ways(i + 1)
		if i+1 < len(s) && (s[i] == '1' || s[i] == '2' && s[i+1] <= '6') {
			memo[i] += ways(i + 2)
		}
		return memo[i]
	}
	return ways(0)
}
