package main

func numSpecial(mat [][]int) int {
	rows, cols := make([]int, len(mat)), make([]int, len(mat[0]))
	for i, row := range mat {
		for j, x := range row {
			rows[i] += x
			cols[j] += x
		}
	}
	count := 0
	for i, row := range mat {
		for j, x := range row {
			if x == 1 && rows[i] == 1 && cols[j] == 1 {
				count++
			}
		}
	}
	return count
}
