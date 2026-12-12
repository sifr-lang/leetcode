package main

func firstMissingPositive(nums []int) int {
	for i, x := range nums {
		if x < 0 {
			nums[i] = 0
		}
	}
	// A negative entry at i marks i+1 as present.
	for _, x := range nums {
		if x < 0 {
			x = -x
		}
		if x < 1 || x > len(nums) {
			continue
		}
		if nums[x-1] > 0 {
			nums[x-1] *= -1
		} else if nums[x-1] == 0 {
			nums[x-1] = -len(nums) - 1
		}
	}
	for i, x := range nums {
		if x >= 0 {
			return i + 1
		}
	}
	return len(nums) + 1
}
