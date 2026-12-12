package main

func checkMove(board [][]byte, rMove, cMove int, color byte) bool {
	board[rMove][cMove] = color
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1}, {1, -1}, {-1, 1}} {
		for step := 1; ; step++ {
			i, j := rMove+step*d[0], cMove+step*d[1]
			if i < 0 || i >= len(board) || j < 0 || j >= len(board[i]) || board[i][j] == '.' {
				break
			}
			if board[i][j] == color {
				if step >= 2 {
					return true
				}
				break
			}
		}
	}
	return false
}
