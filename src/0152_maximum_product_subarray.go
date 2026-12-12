package main

import "slices"

func maxProduct(nums []int) int {
	best, high, low := slices.Max(nums), 1, 1
	for _, x := range nums {
		high, low = max(x, x*high, x*low), min(x, x*high, x*low)
		best = max(best, high)
	}
	return best
}
