package main

import "testing"

func TestExample1(t *testing.T) {
	nums1 := []int{1, 2, 3, 0, 0, 0}
	m := 3
	nums2 := []int{2, 5, 6}
	n := 3
	merge(nums1, m, nums2, n)
	checkSlice(t, nums1, []int{1, 2, 2, 3, 5, 6})
}

func TestExample2(t *testing.T) {
	nums1 := []int{1}
	m := 1
	nums2 := []int{}
	n := 0
	merge(nums1, m, nums2, n)
	checkSlice(t, nums1, []int{1})
}

func TestExample3(t *testing.T) {
	nums1 := []int{0}
	m := 0
	nums2 := []int{1}
	n := 1
	merge(nums1, m, nums2, n)
	checkSlice(t, nums1, []int{1})
}
