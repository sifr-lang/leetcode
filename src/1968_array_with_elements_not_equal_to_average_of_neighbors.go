package main

import "slices"

func rearrangeArray(nums []int) []int {
	slices.Sort(nums)
	result := make([]int, len(nums))
	i := 0
	for start := range 2 {
		for j := start; j < len(nums); j += 2 {
			result[j] = nums[i]
			i++
		}
	}
	return result
}
