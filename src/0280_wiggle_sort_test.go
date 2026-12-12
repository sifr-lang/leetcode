package main

import "testing"

func TestExample1(t *testing.T) {
	nums := []int{3, 5, 2, 1, 6, 4}
	wiggleSort(nums)
	checkSlice(t, nums, []int{3, 5, 1, 6, 2, 4})
}

func TestExample2(t *testing.T) {
	nums := []int{6, 6, 5, 6, 3, 8}
	wiggleSort(nums)
	checkSlice(t, nums, []int{6, 6, 5, 6, 3, 8})
}
