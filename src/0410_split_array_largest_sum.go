package main

import "slices"

func splitArray(nums []int, k int) int {
	lo, hi := slices.Max(nums), 0
	for _, x := range nums {
		hi += x
	}
	for lo < hi {
		limit := lo + (hi-lo)/2
		parts, sum := 1, 0
		for _, x := range nums {
			if sum+x > limit {
				parts++
				sum = 0
			}
			sum += x
		}
		if parts > k {
			lo = limit + 1
		} else {
			hi = limit
		}
	}
	return lo
}
