package main

import "slices"

func lengthOfLIS(nums []int) int {
	var tails []int
	for _, x := range nums {
		i, _ := slices.BinarySearch(tails, x)
		if i == len(tails) {
			tails = append(tails, x)
		} else {
			tails[i] = x
		}
	}
	return len(tails)
}
