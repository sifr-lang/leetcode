package main

func setZeroes(matrix [][]int) {
	rows, cols := make([]bool, len(matrix)), make([]bool, len(matrix[0]))
	for i, row := range matrix {
		for j, x := range row {
			if x == 0 {
				rows[i], cols[j] = true, true
			}
		}
	}
	for i, row := range matrix {
		for j := range row {
			if rows[i] || cols[j] {
				row[j] = 0
			}
		}
	}
}
