package main

func maxProduct(s string) int {
	limit := 1 << len(s)
	left, right := make([]int, limit), make([]int, limit)
	for i := range len(s) {
		for mask := 1 << i; mask < 1<<(i+1); mask++ {
			right[mask] = i
		}
		for mask := 1 << i; mask < limit; mask += 1 << (i + 1) {
			left[mask] = i
		}
	}
	// Memoize the longest palindromic subsequence for each set of positions.
	memo := make([]int, limit)
	var length func(int) int
	length = func(mask int) int {
		if mask == 0 || memo[mask] > 0 {
			return memo[mask]
		}
		l, r := left[mask], right[mask]
		if l == r {
			return 1
		}
		a, b := 1<<l, 1<<r
		best := max(length(mask-a), length(mask-b))
		middle := length(mask - a - b)
		if s[l] == s[r] {
			best = max(best, 2+middle)
		}
		memo[mask] = best
		return best
	}
	best := 0
	for mask := 1; mask < limit; mask++ {
		best = max(best, length(mask)*length(limit-1-mask))
	}
	return best
}
