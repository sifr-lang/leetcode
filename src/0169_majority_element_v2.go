package main

func majorityElement(nums []int) int {
	candidate, count := nums[0], 0
	for _, x := range nums {
		if count == 0 {
			candidate = x
		}
		if x == candidate {
			count++
		} else {
			count--
		}
	}
	return candidate
}
