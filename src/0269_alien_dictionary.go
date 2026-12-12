package main

import (
	"slices"
	"strings"
)

func alienOrder(words []string) string {
	adj := map[byte][]byte{}
	var letters []byte
	for _, word := range words {
		for i := range len(word) {
			c := word[i]
			if _, ok := adj[c]; !ok {
				adj[c] = nil
				letters = append(letters, c)
			}
		}
	}
	for i := 1; i < len(words); i++ {
		a, b := words[i-1], words[i]
		if len(a) > len(b) && strings.HasPrefix(a, b) {
			return ""
		}
		for j := range min(len(a), len(b)) {
			if a[j] != b[j] {
				if !slices.Contains(adj[a[j]], b[j]) {
					adj[a[j]] = append(adj[a[j]], b[j])
				}
				break
			}
		}
	}
	active := map[byte]bool{}
	var order []byte
	var visit func(byte) bool
	visit = func(c byte) bool {
		if visiting, ok := active[c]; ok {
			return !visiting
		}
		active[c] = true
		for _, next := range adj[c] {
			if !visit(next) {
				return false
			}
		}
		active[c] = false
		order = append(order, c)
		return true
	}
	for _, c := range letters {
		if !visit(c) {
			return ""
		}
	}
	slices.Reverse(order)
	return string(order)
}
