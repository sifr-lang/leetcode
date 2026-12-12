package main

func countSubstrings(s string) int {
	chars := []rune(s)
	count := 0
	for i := range chars {
		for _, end := range []int{i, i + 1} {
			for l, r := i, end; l >= 0 && r < len(chars) && chars[l] == chars[r]; l, r = l-1, r+1 {
				count++
			}
		}
	}
	return count
}
