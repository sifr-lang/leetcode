package main

func minWindow(s, t string) string {
	if t == "" {
		return ""
	}
	need, window := map[byte]int{}, map[byte]int{}
	for i := range len(t) {
		need[t[i]]++
	}
	left, matched := 0, 0
	best := ""
	for right := range len(s) {
		c := s[right]
		window[c]++
		if window[c] == need[c] {
			matched++
		}
		for matched == len(need) {
			if best == "" || right-left+1 < len(best) {
				best = s[left : right+1]
			}
			x := s[left]
			window[x]--
			if window[x] < need[x] {
				matched--
			}
			left++
		}
	}
	return best
}
