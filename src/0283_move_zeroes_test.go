package main

import "testing"

func TestExample1(t *testing.T) {
	nums := []int{0, 1, 0, 3, 12}
	moveZeroes(nums)
	checkSlice(t, nums, []int{1, 3, 12, 0, 0})
}

func TestExample2(t *testing.T) {
	nums := []int{0}
	moveZeroes(nums)
	checkSlice(t, nums, []int{0})
}
