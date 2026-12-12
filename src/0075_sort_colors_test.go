package main

import "testing"

func TestExample1(t *testing.T) {
	nums := []int{2, 0, 2, 1, 1, 0}
	sortColors(nums)
	checkSlice(t, nums, []int{0, 0, 1, 1, 2, 2})
}

func TestExample2(t *testing.T) {
	nums := []int{2, 0, 1}
	sortColors(nums)
	checkSlice(t, nums, []int{0, 1, 2})
}
