package main

func maxArea(height []int) int {
	best := 0
	for l, r := 0, len(height)-1; l < r; {
		best = max(best, (r-l)*min(height[l], height[r]))
		if height[l] > height[r] {
			r--
		} else {
			l++
		}
	}
	return best
}
