package main

func numSubarraysWithSum(nums []int, goal int) int {
	atMost := func(limit int) int {
		if limit < 0 {
			return 0
		}
		sum, count, left := 0, 0, 0
		for right, x := range nums {
			sum += x
			for sum > limit {
				sum -= nums[left]
				left++
			}
			count += right - left + 1
		}
		return count
	}
	return atMost(goal) - atMost(goal-1)
}
