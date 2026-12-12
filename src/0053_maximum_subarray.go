package main

func maxSubArray(nums []int) int {
	best, sum := nums[0], 0
	for _, x := range nums {
		sum = max(0, sum) + x
		best = max(best, sum)
	}
	return best
}
