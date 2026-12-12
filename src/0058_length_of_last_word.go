package main

import (
	"strings"
	"unicode"
)

func lengthOfLastWord(s string) int {
	chars := []rune(strings.TrimRightFunc(s, unicode.IsSpace))
	for i := len(chars) - 1; i >= 0; i-- {
		if unicode.IsSpace(chars[i]) {
			return len(chars) - i - 1
		}
	}
	return len(chars)
}
