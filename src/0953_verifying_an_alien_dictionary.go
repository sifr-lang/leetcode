package main

import "strings"

func isAlienSorted(words []string, order string) bool {
	rank := map[byte]int{}
	for i := range len(order) {
		rank[order[i]] = i
	}
	for i := 1; i < len(words); i++ {
		a, b := words[i-1], words[i]
		if len(a) > len(b) && strings.HasPrefix(a, b) {
			return false
		}
		for j := range min(len(a), len(b)) {
			if a[j] != b[j] {
				if rank[a[j]] > rank[b[j]] {
					return false
				}
				break
			}
		}
	}
	return true
}
