package main

import "slices"

func partition(s string) [][]string {
	var result [][]string
	var visit func(int, []string)
	visit = func(start int, path []string) {
		if start == len(s) {
			result = append(result, slices.Clone(path))
			return
		}
		for end := start + 1; end <= len(s); end++ {
			part := s[start:end]
			if palindrome(part) {
				visit(end, append(path, part))
			}
		}
	}
	visit(0, nil)
	return result
}

func palindrome(s string) bool {
	for l, r := 0, len(s)-1; l < r; l, r = l+1, r-1 {
		if s[l] != s[r] {
			return false
		}
	}
	return true
}
