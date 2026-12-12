package main

import "slices"

func permute(nums []int) [][]int {
	if len(nums) == 1 {
		return [][]int{nums}
	}
	var out [][]int
	for range len(nums) {
		first := nums[0]
		for _, p := range permute(slices.Clone(nums[1:])) {
			out = append(out, append(p, first))
		}
		nums = append(nums[1:], first)
	}
	return out
}
