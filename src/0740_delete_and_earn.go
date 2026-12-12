package main

import "slices"

func deleteAndEarn(nums []int) int {
	points := make([]int, slices.Max(nums)+1)
	for _, x := range nums {
		points[x] += x
	}
	prev, best := 0, 0
	for _, x := range points {
		prev, best = best, max(best, prev+x)
	}
	return best
}
