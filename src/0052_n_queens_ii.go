package main

func totalNQueens(n int) int {
	cols, up, down := map[int]bool{}, map[int]bool{}, map[int]bool{}
	var visit func(int) int
	visit = func(row int) int {
		if row == n {
			return 1
		}
		count := 0
		for col := range n {
			a, b := row+col, row-col
			if cols[col] || up[a] || down[b] {
				continue
			}
			cols[col], up[a], down[b] = true, true, true
			count += visit(row + 1)
			delete(cols, col)
			delete(up, a)
			delete(down, b)
		}
		return count
	}
	return visit(0)
}
