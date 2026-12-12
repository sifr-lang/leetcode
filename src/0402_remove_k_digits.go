package main

import "strings"

func removeKdigits(num string, k int) string {
	var stack []byte
	for i := range len(num) {
		for k > 0 && len(stack) > 0 && stack[len(stack)-1] > num[i] {
			stack = stack[:len(stack)-1]
			k--
		}
		stack = append(stack, num[i])
	}
	result := strings.TrimLeft(string(stack[:len(stack)-k]), "0")
	if result == "" {
		return "0"
	}
	return result
}
