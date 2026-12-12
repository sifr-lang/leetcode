package main

func isSubsequence(s, t string) bool {
	a, b := []rune(s), []rune(t)
	i := 0
	for _, c := range b {
		if i < len(a) && a[i] == c {
			i++
		}
	}
	return i == len(a)
}
