package main

type trie struct {
	children map[byte]*trie
	index    int
}

type WordFilter struct{ root *trie }

func Constructor(words []string) WordFilter {
	root := &trie{index: -1}
	for index, word := range words {
		for i := 0; i <= len(word); i++ {
			for j := 0; j <= len(word); j++ {
				key := word[i:] + "{" + word[:j]
				node := root
				for k := range len(key) {
					c := key[k]
					if node.children == nil {
						node.children = map[byte]*trie{}
					}
					if node.children[c] == nil {
						node.children[c] = &trie{index: -1}
					}
					node = node.children[c]
				}
				node.index = index
			}
		}
	}
	return WordFilter{root}
}

func (f *WordFilter) F(prefix, suffix string) int {
	node := f.root
	key := suffix + "{" + prefix
	for i := range len(key) {
		node = node.children[key[i]]
		if node == nil {
			return -1
		}
	}
	return node.index
}
