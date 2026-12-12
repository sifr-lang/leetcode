package main

import "slices"

func snakesAndLadders(board [][]int) int {
	n := len(board)
	slices.Reverse(board)
	seen := map[int]bool{1: true}
	queue := []int{1}
	for moves := 0; len(queue) > 0; moves++ {
		for range len(queue) {
			pos := queue[0]
			queue = queue[1:]
			if pos == n*n {
				return moves
			}
			for next := pos + 1; next <= min(pos+6, n*n); next++ {
				row, col := (next-1)/n, (next-1)%n
				if row%2 != 0 {
					col = n - 1 - col
				}
				dest := board[row][col]
				if dest == -1 {
					dest = next
				}
				if !seen[dest] {
					seen[dest] = true
					queue = append(queue, dest)
				}
			}
		}
	}
	return -1
}
