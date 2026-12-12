package main

func sortedSquares(nums []int) []int {
	result := make([]int, len(nums))
	l, r := 0, len(nums)-1
	for i := len(nums) - 1; i >= 0; i-- {
		a, b := nums[l]*nums[l], nums[r]*nums[r]
		if a > b {
			result[i] = a
			l++
		} else {
			result[i] = b
			r--
		}
	}
	return result
}
