package main

func minSubArrayLen(target int, nums []int) int {
	best, left, total := len(nums)+1, 0, 0
	for right, x := range nums {
		total += x
		for total >= target {
			best = min(best, right-left+1)
			total -= nums[left]
			left++
		}
	}
	if best > len(nums) {
		return 0
	}
	return best
}
