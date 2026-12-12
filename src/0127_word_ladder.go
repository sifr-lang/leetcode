package main

func ladderLength(beginWord, endWord string, wordList []string) int {
	// Pack each lowercase letter into five bits.
	encode := func(word string) uint64 {
		var code uint64
		for _, c := range word {
			code = code<<5 | uint64(c-'a'+1)
		}
		return code
	}
	words, seen := map[uint64]bool{}, map[uint64]bool{}
	for _, word := range wordList {
		words[encode(word)] = true
	}
	queue := []uint64{encode(beginWord)}
	goal := encode(endWord)
	for depth := 1; len(queue) > 0; depth++ {
		for range len(queue) {
			word := queue[0]
			queue = queue[1:]
			if word == goal {
				return depth
			}
			for i := range len(beginWord) {
				shift := 5 * i
				base := word &^ (31 << shift)
				for c := uint64(1); c <= 26; c++ {
					next := base | c<<shift
					if words[next] && !seen[next] {
						seen[next] = true
						queue = append(queue, next)
					}
				}
			}
		}
	}
	return 0
}
