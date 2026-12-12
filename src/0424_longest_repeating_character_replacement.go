package main

func characterReplacement(s string, k int) int {
	counts := map[byte]int{}
	best, left, most := 0, 0, 0
	for right := range len(s) {
		c := s[right]
		counts[c]++
		most = max(most, counts[c])
		for right-left+1-most > k {
			counts[s[left]]--
			left++
		}
		best = max(best, right-left+1)
	}
	return best
}
