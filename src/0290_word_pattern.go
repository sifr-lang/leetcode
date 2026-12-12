package main

import "strings"

func wordPattern(pattern, s string) bool {
	words := strings.Fields(s)
	if len(words) != len(pattern) {
		return false
	}
	forward, back := map[byte]string{}, map[string]byte{}
	for i, word := range words {
		c := pattern[i]
		if w, ok := forward[c]; ok && w != word {
			return false
		}
		if x, ok := back[word]; ok && x != c {
			return false
		}
		forward[c], back[word] = word, c
	}
	return true
}
