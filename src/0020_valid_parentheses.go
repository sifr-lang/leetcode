package main

func isValid(s string) bool {
	opening := map[rune]rune{')': '(', ']': '[', '}': '{'}
	var stack []rune
	for _, c := range s {
		if c == '(' || c == '[' || c == '{' {
			stack = append(stack, c)
			continue
		}
		if len(stack) == 0 || stack[len(stack)-1] != opening[c] {
			return false
		}
		stack = stack[:len(stack)-1]
	}
	return len(stack) == 0
}
