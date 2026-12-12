package main

import (
	"bytes"
	"slices"
)

func solveNQueens(n int) [][]string {
	attacks := make([][]int, n)
	for i := range attacks {
		attacks[i] = make([]int, n)
	}
	mark := func(row, col, delta int) {
		for i := range n {
			attacks[row][i] += delta
			attacks[i][col] += delta
		}
		for _, d := range [][2]int{{-1, 1}, {1, 1}, {1, -1}, {-1, -1}} {
			for i, j := row+d[0], col+d[1]; i >= 0 && i < n && j >= 0 && j < n; i, j = i+d[0], j+d[1] {
				attacks[i][j] += delta
			}
		}
		// Queens are marked -1, and attacked squares have positive counts.
		attacks[row][col] -= 3 * delta
	}
	var solutions [][]string
	var visit func(int)
	visit = func(row int) {
		if row == n {
			board := make([]string, n)
			for i, line := range attacks {
				buf := bytes.Repeat([]byte("."), n)
				buf[slices.Index(line, -1)] = 'Q'
				board[i] = string(buf)
			}
			solutions = append(solutions, board)
			return
		}
		for col, count := range attacks[row] {
			if count == 0 {
				mark(row, col, 1)
				visit(row + 1)
				mark(row, col, -1)
			}
		}
	}
	visit(0)
	return solutions
}
