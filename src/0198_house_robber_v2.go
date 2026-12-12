package main

func rob(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	if len(nums) == 1 {
		return nums[0]
	}
	prev, best := nums[0], max(nums[0], nums[1])
	for _, v := range nums[2:] {
		prev, best = best, max(best, prev+v)
	}
	return best
}
