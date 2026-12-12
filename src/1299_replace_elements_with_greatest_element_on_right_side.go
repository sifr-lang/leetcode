package main

import "slices"

func replaceElements(arr []int) []int {
	result := make([]int, len(arr))
	largest := -1
	for i, x := range slices.Backward(arr) {
		result[i] = largest
		largest = max(largest, x)
	}
	return result
}
