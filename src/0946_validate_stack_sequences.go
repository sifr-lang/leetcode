package main

func validateStackSequences(pushed, popped []int) bool {
	var stack []int
	i := 0
	for _, x := range pushed {
		stack = append(stack, x)
		for len(stack) > 0 && i < len(popped) && stack[len(stack)-1] == popped[i] {
			stack = stack[:len(stack)-1]
			i++
		}
	}
	return len(stack) == 0
}
