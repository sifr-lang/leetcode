package main

import "strings"

func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	for i, c := range strs[0] {
		for _, s := range strs[1:] {
			if i >= len(s) || !strings.HasPrefix(s[i:], string(c)) {
				return strs[0][:i]
			}
		}
	}
	return strs[0]
}
