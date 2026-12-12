package main

import "strings"

func repeatedSubstringPattern(s string) bool {
	twice := s + s
	return strings.Contains(twice[1:len(twice)-1], s)
}
