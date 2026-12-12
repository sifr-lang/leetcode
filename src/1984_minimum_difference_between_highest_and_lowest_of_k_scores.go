package main

import (
	"math"
	"slices"
)

func minimumDifference(nums []int, k int) int {
	slices.Sort(nums)
	best := math.MaxInt
	for i := k - 1; i < len(nums); i++ {
		best = min(best, nums[i]-nums[i-k+1])
	}
	return best
}
