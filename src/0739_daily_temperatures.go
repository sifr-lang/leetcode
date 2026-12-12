package main

func dailyTemperatures(temperatures []int) []int {
	waits := make([]int, len(temperatures))
	var stack []int
	for i, t := range temperatures {
		for len(stack) > 0 && temperatures[stack[len(stack)-1]] < t {
			j := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			waits[j] = i - j
		}
		stack = append(stack, i)
	}
	return waits
}
