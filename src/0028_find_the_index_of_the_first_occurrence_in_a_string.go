package main

func strStr(haystack, needle string) int {
	if needle == "" {
		return 0
	}
	// Each entry gives the longest proper prefix that is also a suffix.
	prefix := make([]int, len(needle))
	for i, j := 1, 0; i < len(needle); i++ {
		for j > 0 && needle[i] != needle[j] {
			j = prefix[j-1]
		}
		if needle[i] == needle[j] {
			j++
		}
		prefix[i] = j
	}
	j := 0
	for i := range len(haystack) {
		for j > 0 && haystack[i] != needle[j] {
			j = prefix[j-1]
		}
		if haystack[i] == needle[j] {
			j++
		}
		if j == len(needle) {
			return i - j + 1
		}
	}
	return -1
}
