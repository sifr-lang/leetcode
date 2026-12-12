package main

func trap(height []int) int {
	if len(height) == 0 {
		return 0
	}
	l, r := 0, len(height)-1
	left, right := height[l], height[r]
	water := 0
	for l < r {
		if left < right {
			l++
			left = max(left, height[l])
			water += left - height[l]
		} else {
			r--
			right = max(right, height[r])
			water += right - height[r]
		}
	}
	return water
}
