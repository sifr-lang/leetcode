package main

import "testing"

func TestExample1(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5, 6, 7}
	k := 3
	rotate(nums, k)
	checkSlice(t, nums, []int{5, 6, 7, 1, 2, 3, 4})
}

func TestExample2(t *testing.T) {
	nums := []int{-1, -100, 3, 99}
	k := 2
	rotate(nums, k)
	checkSlice(t, nums, []int{3, 99, -1, -100})
}
