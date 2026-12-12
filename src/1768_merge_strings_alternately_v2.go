package main

import "strings"

func mergeAlternately(a, b string) string {
	var result strings.Builder
	n := min(len(a), len(b))
	for i := range n {
		result.WriteByte(a[i])
		result.WriteByte(b[i])
	}
	result.WriteString(a[n:])
	result.WriteString(b[n:])
	return result.String()
}
