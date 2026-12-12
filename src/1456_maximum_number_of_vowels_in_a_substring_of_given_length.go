package main

import "strings"

func maxVowels(s string, k int) int {
	count, best := 0, 0
	for i := range len(s) {
		if strings.IndexByte("aeiou", s[i]) >= 0 {
			count++
		}
		if i >= k && strings.IndexByte("aeiou", s[i-k]) >= 0 {
			count--
		}
		best = max(best, count)
	}
	return best
}
