package main

func largestRectangleArea(heights []int) int {
	heights = append(append([]int{0}, heights...), 0)
	stack := []int{0}
	best := 0
	for i := 1; i < len(heights); i++ {
		for heights[stack[len(stack)-1]] > heights[i] {
			h := heights[stack[len(stack)-1]]
			stack = stack[:len(stack)-1]
			best = max(best, h*(i-1-stack[len(stack)-1]))
		}
		stack = append(stack, i)
	}
	return best
}
