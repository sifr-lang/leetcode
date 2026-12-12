package main

import "strings"

func findGoodStrings(n int, s1, s2, evil string) int {
	const mod = 1_000_000_007
	// Track the longest suffix that matches a prefix of the forbidden word.
	prefix := make([]int, len(evil))
	advance := func(j int, c byte) int {
		for j > 0 && evil[j] != c {
			j = prefix[j-1]
		}
		if evil[j] == c {
			j++
		}
		return j
	}
	for i := 1; i < len(evil); i++ {
		prefix[i] = advance(prefix[i-1], evil[i])
	}
	type state struct {
		pos, matched    int
		skipping, tight bool
	}
	good := func(bound string) int {
		memo := map[state]int{}
		var count func(state) int
		count = func(s state) int {
			if s.matched == len(evil) {
				return 0
			}
			if s.pos == n {
				if s.skipping {
					return 0
				}
				return 1
			}
			if v, ok := memo[s]; ok {
				return v
			}
			limit := byte('z')
			if s.tight {
				limit = bound[s.pos]
			}
			total := 0
			if s.skipping {
				total = count(state{s.pos + 1, 0, true, false})
			}
			for c := byte('a'); c <= limit; c++ {
				total += count(state{s.pos + 1, advance(s.matched, c), false, s.tight && c == limit})
			}
			memo[s] = total % mod
			return memo[s]
		}
		return count(state{skipping: true, tight: true})
	}
	result := good(s2) - good(s1)
	if !strings.Contains(s1, evil) {
		result++
	}
	return (result + mod) % mod
}
