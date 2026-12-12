package main

func productExceptSelf(nums []int) []int {
	result := make([]int, len(nums))
	left, right := 1, 1
	for i, v := range nums {
		result[i] = left
		left *= v
	}
	for i := len(nums) - 1; i >= 0; i-- {
		result[i] *= right
		right *= nums[i]
	}
	return result
}
