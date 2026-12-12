package main

import "slices"

func exist(board [][]byte, word string) bool {
	if len(word) > len(board)*len(board[0]) {
		return false
	}
	var counts [256]int
	seen := make([][]bool, len(board))
	for i, row := range board {
		seen[i] = make([]bool, len(row))
		for _, c := range row {
			counts[c]++
		}
	}
	letters := []byte(word)
	if counts[letters[0]] > counts[letters[len(letters)-1]] {
		slices.Reverse(letters)
	}
	for _, c := range letters {
		counts[c]--
		if counts[c] < 0 {
			return false
		}
	}
	var visit func(int, int, int) bool
	visit = func(i, j, k int) bool {
		if i < 0 || i >= len(board) || j < 0 || j >= len(board[i]) || seen[i][j] || board[i][j] != letters[k] {
			return false
		}
		if k+1 == len(letters) {
			return true
		}
		seen[i][j] = true
		found := visit(i+1, j, k+1) || visit(i, j+1, k+1) || visit(i-1, j, k+1) || visit(i, j-1, k+1)
		seen[i][j] = false
		return found
	}
	for i, row := range board {
		for j := range row {
			if visit(i, j, 0) {
				return true
			}
		}
	}
	return false
}
