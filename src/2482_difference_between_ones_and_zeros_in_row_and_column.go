package main

func onesMinusZeros(grid [][]int) [][]int {
	rows, cols := make([]int, len(grid)), make([]int, len(grid[0]))
	for i, row := range grid {
		for j, x := range row {
			rows[i] += 2*x - 1
			cols[j] += 2*x - 1
		}
	}
	result := make([][]int, len(rows))
	for i, r := range rows {
		result[i] = make([]int, len(cols))
		for j, c := range cols {
			result[i][j] = r + c
		}
	}
	return result
}
