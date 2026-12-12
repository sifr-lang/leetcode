package main

func minOperations(nums []int, x int) int {
	target := -x
	for _, v := range nums {
		target += v
	}
	if target < 0 {
		return -1
	}
	left, total, best := 0, 0, -1
	for right, v := range nums {
		total += v
		for total > target && left <= right {
			total -= nums[left]
			left++
		}
		if total == target {
			best = max(best, right-left+1)
		}
	}
	if best < 0 {
		return -1
	}
	return len(nums) - best
}
