package main

import "strings"

func removeDuplicates(s string, k int) string {
	type run struct {
		letter rune
		count  int
	}
	var stack []run
	for _, c := range s {
		if len(stack) == 0 || stack[len(stack)-1].letter != c {
			stack = append(stack, run{letter: c})
		}
		last := &stack[len(stack)-1]
		last.count++
		if last.count == k {
			stack = stack[:len(stack)-1]
		}
	}
	var b strings.Builder
	for _, r := range stack {
		for range r.count {
			b.WriteRune(r.letter)
		}
	}
	return b.String()
}
