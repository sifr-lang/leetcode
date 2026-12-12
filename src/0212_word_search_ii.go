package main

func findWords(board [][]byte, words []string) []string {
	type trie struct {
		children [26]*trie
		word     string
	}
	root := new(trie)
	for _, word := range words {
		node := root
		for _, c := range word {
			i := c - 'a'
			if node.children[i] == nil {
				node.children[i] = new(trie)
			}
			node = node.children[i]
		}
		node.word = word
	}
	var found []string
	var visit func(int, int, *trie)
	visit = func(i, j int, node *trie) {
		if i < 0 || i >= len(board) || j < 0 || j >= len(board[i]) || board[i][j] == '#' {
			return
		}
		c := board[i][j]
		node = node.children[c-'a']
		if node == nil {
			return
		}
		if node.word != "" {
			found = append(found, node.word)
			node.word = ""
		}
		board[i][j] = '#'
		visit(i+1, j, node)
		visit(i-1, j, node)
		visit(i, j+1, node)
		visit(i, j-1, node)
		board[i][j] = c
	}
	for i, row := range board {
		for j := range row {
			visit(i, j, root)
		}
	}
	return found
}
