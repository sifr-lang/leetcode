package main

func diagonalSum(mat [][]int) int {
	n, total := len(mat), 0
	for i, row := range mat {
		total += row[i] + row[n-1-i]
	}
	if n%2 != 0 {
		total -= mat[n/2][n/2]
	}
	return total
}
