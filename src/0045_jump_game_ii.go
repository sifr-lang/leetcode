package main

func jump(nums []int) int {
	jumps := 0
	for left, right := 0, 0; right < len(nums)-1; {
		farthest := right
		for i := left; i <= right; i++ {
			farthest = max(farthest, i+nums[i])
		}
		if farthest == right {
			return -1
		}
		left, right = right+1, farthest
		jumps++
	}
	return jumps
}
