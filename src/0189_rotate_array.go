package main

import "slices"

func rotate(nums []int, k int) {
	if len(nums) == 0 {
		return
	}
	k %= len(nums)
	slices.Reverse(nums)
	slices.Reverse(nums[:k])
	slices.Reverse(nums[k:])
}
