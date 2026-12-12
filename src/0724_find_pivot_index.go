package main

func pivotIndex(nums []int) int {
	total, left := 0, 0
	for _, x := range nums {
		total += x
	}
	for i, x := range nums {
		if left == total-left-x {
			return i
		}
		left += x
	}
	return -1
}
