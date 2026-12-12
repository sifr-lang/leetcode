package main

func rob(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	if len(nums) == 1 {
		return nums[0]
	}
	linear := func(houses []int) int {
		prev, best := 0, 0
		for _, x := range houses {
			prev, best = best, max(best, prev+x)
		}
		return best
	}
	return max(linear(nums[1:]), linear(nums[:len(nums)-1]))
}
