package main

func shiftGrid(grid [][]int, k int) [][]int {
	rows, cols := len(grid), len(grid[0])
	out := make([][]int, rows)
	for i := range out {
		out[i] = make([]int, cols)
	}
	for i, row := range grid {
		for j, x := range row {
			pos := (i*cols + j + k) % (rows * cols)
			out[pos/cols][pos%cols] = x
		}
	}
	return out
}
