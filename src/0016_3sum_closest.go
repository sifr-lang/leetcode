package main

import "slices"

func threeSumClosest(nums []int, target int) int {
	slices.Sort(nums)
	best := nums[0] + nums[1] + nums[2]
	for i, x := range nums {
		for l, r := i+1, len(nums)-1; l < r; {
			sum := x + nums[l] + nums[r]
			if abs(sum-target) < abs(best-target) {
				best = sum
			}
			if sum < target {
				l++
			} else if sum > target {
				r--
			} else {
				return target
			}
		}
	}
	return best
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
