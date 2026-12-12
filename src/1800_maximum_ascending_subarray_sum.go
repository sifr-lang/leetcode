package main

func maxAscendingSum(nums []int) int {
	sum, best := nums[0], nums[0]
	for i := 1; i < len(nums); i++ {
		if nums[i] <= nums[i-1] {
			sum = 0
		}
		sum += nums[i]
		best = max(best, sum)
	}
	return best
}
