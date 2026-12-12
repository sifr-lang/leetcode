package main

import (
	"bytes"
	"strconv"
)

func decodeString(s string) string {
	var stack []byte
	for i := range len(s) {
		if s[i] != ']' {
			stack = append(stack, s[i])
			continue
		}
		open := bytes.LastIndexByte(stack, '[')
		start := open
		for start > 0 && stack[start-1] >= '0' && stack[start-1] <= '9' {
			start--
		}
		count, err := strconv.Atoi(string(stack[start:open]))
		if err != nil {
			panic(err)
		}
		stack = append(stack[:start], bytes.Repeat(stack[open+1:], count)...)
	}
	return string(stack)
}
