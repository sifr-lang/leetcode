package main

func findAnagrams(s, p string) []int {
	var need, window [26]int
	for _, c := range p {
		need[c-'a']++
	}
	var result []int
	for i, c := range s {
		window[c-'a']++
		if i >= len(p) {
			window[s[i-len(p)]-'a']--
		}
		if window == need {
			result = append(result, i+1-len(p))
		}
	}
	return result
}
