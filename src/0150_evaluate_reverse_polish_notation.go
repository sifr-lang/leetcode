package main

import (
	"strconv"
	"strings"
)

func evalRPN(tokens []string) int {
	var stack []int
	for _, token := range tokens {
		if len(token) != 1 || !strings.Contains("+-*/", token) {
			v, err := strconv.Atoi(token)
			if err != nil {
				panic(err)
			}
			stack = append(stack, v)
			continue
		}
		i := len(stack) - 2
		a, b := stack[i], stack[i+1]
		stack = stack[:i+1]
		switch token {
		case "+":
			stack[i] = a + b
		case "-":
			stack[i] = a - b
		case "*":
			stack[i] = a * b
		case "/":
			stack[i] = a / b
		}
	}
	return stack[0]
}
