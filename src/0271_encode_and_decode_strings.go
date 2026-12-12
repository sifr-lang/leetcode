package main

import (
	"strconv"
	"strings"
)

func encode(strs []string) string {
	var b strings.Builder
	for _, s := range strs {
		b.WriteString(strconv.Itoa(len(s)))
		b.WriteByte('#')
		b.WriteString(s)
	}
	return b.String()
}

func decode(s string) []string {
	var result []string
	for s != "" {
		size, rest, ok := strings.Cut(s, "#")
		n, err := strconv.Atoi(size)
		if !ok || err != nil || n < 0 || n > len(rest) {
			return nil
		}
		result = append(result, rest[:n])
		s = rest[n:]
	}
	return result
}
