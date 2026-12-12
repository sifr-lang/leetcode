package main

import "slices"

func lengthOfLongestSubstring(s string) int {
	var window []rune
	longest := 0
	for _, c := range s {
		for slices.Contains(window, c) {
			window = window[1:]
		}
		window = append(window, c)
		longest = max(longest, len(window))
	}
	return longest
}
