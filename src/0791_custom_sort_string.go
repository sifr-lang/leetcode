package main

import "strings"

func customSortString(order, s string) string {
	counts := map[rune]int{}
	for _, c := range s {
		counts[c]++
	}
	var out strings.Builder
	for _, part := range []string{order, s} {
		for _, c := range part {
			for range counts[c] {
				out.WriteRune(c)
			}
			delete(counts, c)
		}
	}
	return out.String()
}
