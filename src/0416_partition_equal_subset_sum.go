package main

import "slices"

func canPartition(nums []int) bool {
	total := 0
	for _, x := range nums {
		total += x
	}
	if total%2 != 0 {
		return false
	}
	sums := map[int]bool{0: true}
	for _, x := range slices.Backward(nums) {
		next := map[int]bool{}
		for sum := range sums {
			if sum+x == total/2 {
				return true
			}
			next[sum+x] = true
			next[sum] = true
		}
		sums = next
	}
	return false
}
