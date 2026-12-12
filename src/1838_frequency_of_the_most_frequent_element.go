package main

import "slices"

func maxFrequency(nums []int, k int) int {
	slices.Sort(nums)
	left, total, best := 0, 0, 0
	for right, x := range nums {
		total += x
		for x*(right-left+1) > total+k {
			total -= nums[left]
			left++
		}
		best = max(best, right-left+1)
	}
	return best
}
