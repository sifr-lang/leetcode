package main

import "slices"

func sortArray(nums []int) []int {
	slices.Sort(nums)
	return nums
}
