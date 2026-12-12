package main

func isValidSudoku(board [][]byte) bool {
	for i := range 9 {
		var seen [3][256]bool
		for j := range 9 {
			for k, c := range [3]byte{board[i][j], board[j][i], board[i/3*3+j/3][i%3*3+j%3]} {
				if c == '.' {
					continue
				}
				if seen[k][c] {
					return false
				}
				seen[k][c] = true
			}
		}
	}
	return true
}
