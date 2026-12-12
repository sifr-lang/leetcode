package main

func numSubmatrixSumTarget(matrix [][]int, target int) int {
	rows, cols := len(matrix), len(matrix[0])
	prefix := make([][]int, rows+1)
	for i := range prefix {
		prefix[i] = make([]int, cols+1)
	}
	for i, row := range matrix {
		for j, x := range row {
			prefix[i+1][j+1] = x + prefix[i][j+1] + prefix[i+1][j] - prefix[i][j]
		}
	}
	result := 0
	for top := range rows {
		for bottom := top + 1; bottom <= rows; bottom++ {
			counts := map[int]int{0: 1}
			for j := 1; j <= cols; j++ {
				sum := prefix[bottom][j] - prefix[top][j]
				result += counts[sum-target]
				counts[sum]++
			}
		}
	}
	return result
}
