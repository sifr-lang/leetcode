package main

import "slices"

func productExceptSelf(nums []int) []int {
	products := make([]int, len(nums))
	prefix := 1
	for i, x := range nums {
		products[i] = prefix
		prefix *= x
	}
	suffix := 1
	for i, x := range slices.Backward(nums) {
		products[i] *= suffix
		suffix *= x
	}
	return products
}
