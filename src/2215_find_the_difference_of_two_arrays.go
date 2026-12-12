package main

import "slices"

func findDifference(nums1, nums2 []int) [][]int {
	a, b := map[int]bool{}, map[int]bool{}
	for _, x := range nums1 {
		a[x] = true
	}
	for _, x := range nums2 {
		b[x] = true
	}
	result := make([][]int, 2)
	for x := range a {
		if !b[x] {
			result[0] = append(result[0], x)
		}
	}
	for x := range b {
		if !a[x] {
			result[1] = append(result[1], x)
		}
	}
	slices.Sort(result[0])
	slices.Sort(result[1])
	return result
}
