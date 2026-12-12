package main

func maxSubArray(nums []int) int {
	best, sum := nums[0], nums[0]
	for _, x := range nums[1:] {
		sum = max(x, sum+x)
		best = max(best, sum)
	}
	return best
}
