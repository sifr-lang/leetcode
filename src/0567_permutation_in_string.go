package main

func checkInclusion(s1, s2 string) bool {
	if len(s1) > len(s2) {
		return false
	}
	var need, window [26]int
	for i := range len(s1) {
		need[s1[i]-'a']++
		window[s2[i]-'a']++
	}
	matches := 0
	for i := range need {
		if need[i] == window[i] {
			matches++
		}
	}
	adjust := func(i byte, delta int) {
		if window[i] == need[i] {
			matches--
		}
		window[i] += delta
		if window[i] == need[i] {
			matches++
		}
	}
	for i := len(s1); i < len(s2); i++ {
		if matches == 26 {
			return true
		}
		adjust(s2[i]-'a', 1)
		adjust(s2[i-len(s1)]-'a', -1)
	}
	return matches == 26
}
