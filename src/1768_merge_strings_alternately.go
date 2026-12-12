package main

import "strings"

func mergeAlternately(word1, word2 string) string {
	a, b := []rune(word1), []rune(word2)
	var result strings.Builder
	for i := range max(len(a), len(b)) {
		if i < len(a) {
			result.WriteRune(a[i])
		}
		if i < len(b) {
			result.WriteRune(b[i])
		}
	}
	return result.String()
}
