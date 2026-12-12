package main

func minFlips(s string) int {
	n := len(s)
	s += s
	diff, best := 0, n
	for i := range len(s) {
		if s[i] != '0'+byte(i%2) {
			diff++
		}
		if i >= n && s[i-n] != '0'+byte((i-n)%2) {
			diff--
		}
		if i >= n-1 {
			best = min(best, diff, n-diff)
		}
	}
	return best
}
