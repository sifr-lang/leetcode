package main

import "strings"

func simplifyPath(path string) string {
	var stack []string
	for part := range strings.SplitSeq(path, "/") {
		switch part {
		case "..":
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case "", ".":
			continue
		default:
			stack = append(stack, part)
		}
	}
	return "/" + strings.Join(stack, "/")
}
