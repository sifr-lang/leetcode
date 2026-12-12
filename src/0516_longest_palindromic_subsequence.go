package main

import "slices"

func longestPalindromeSubseq(s string) int {
	reversed := []byte(s)
	slices.Reverse(reversed)
	memo := map[[2]int]int{}
	var lcs func(int, int) int
	lcs = func(i, j int) int {
		if i == len(s) || j == len(s) {
			return 0
		}
		key := [2]int{i, j}
		if n, ok := memo[key]; ok {
			return n
		}
		if s[i] == reversed[j] {
			memo[key] = 1 + lcs(i+1, j+1)
		} else {
			memo[key] = max(lcs(i+1, j), lcs(i, j+1))
		}
		return memo[key]
	}
	return lcs(0, 0)
}
