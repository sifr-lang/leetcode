package main

func longestPalindrome(s string) string {
	chars := []rune(s)
	start, end := 0, 0
	for i := range chars {
		for _, right := range []int{i, i + 1} {
			for l, r := i, right; l >= 0 && r < len(chars) && chars[l] == chars[r]; l, r = l-1, r+1 {
				if r-l+1 > end-start {
					start, end = l, r+1
				}
			}
		}
	}
	return string(chars[start:end])
}
