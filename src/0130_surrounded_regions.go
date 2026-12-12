package main

func solve(board [][]byte) {
	rows, cols := len(board), len(board[0])
	safe := map[[2]int]bool{}
	var visit func(int, int)
	visit = func(i, j int) {
		key := [2]int{i, j}
		if i < 0 || i >= rows || j < 0 || j >= cols || board[i][j] != 'O' || safe[key] {
			return
		}
		safe[key] = true
		visit(i-1, j)
		visit(i+1, j)
		visit(i, j-1)
		visit(i, j+1)
	}
	for i := range rows {
		visit(i, 0)
		visit(i, cols-1)
	}
	for j := range cols {
		visit(0, j)
		visit(rows-1, j)
	}
	for i, row := range board {
		for j, c := range row {
			if c == 'O' && !safe[[2]int{i, j}] {
				row[j] = 'X'
			}
		}
	}
}
