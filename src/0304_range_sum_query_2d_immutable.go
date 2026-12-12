package main

type NumMatrix struct{ prefix [][]int }

func Constructor(matrix [][]int) NumMatrix {
	sums := make([][]int, len(matrix)+1)
	for i := range sums {
		sums[i] = make([]int, len(matrix[0])+1)
	}
	for i, row := range matrix {
		for j, x := range row {
			sums[i+1][j+1] = x + sums[i][j+1] + sums[i+1][j] - sums[i][j]
		}
	}
	return NumMatrix{sums}
}

func (m *NumMatrix) SumRegion(r1, c1, r2, c2 int) int {
	p := m.prefix
	return p[r2+1][c2+1] - p[r1][c2+1] - p[r2+1][c1] + p[r1][c1]
}
