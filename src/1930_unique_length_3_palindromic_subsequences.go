package main

import "math/bits"

func countPalindromicSubsequence(s string) int {
	var first, last [26]int
	for i := range first {
		first[i] = -1
	}
	for i, c := range s {
		j := c - 'a'
		if first[j] < 0 {
			first[j] = i
		}
		last[j] = i
	}
	result := 0
	for i, start := range first {
		if start < 0 || last[i] <= start {
			continue
		}
		var mask uint32
		for _, c := range s[start+1 : last[i]] {
			mask |= 1 << (c - 'a')
		}
		result += bits.OnesCount32(mask)
	}
	return result
}
