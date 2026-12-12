package main

import "testing"

func TestExample1(t *testing.T) {
	matrix := [][]int{{1, 1, 1}, {1, 0, 1}, {1, 1, 1}}
	setZeroes(matrix)
	checkRows(t, matrix, [][]int{{1, 0, 1}, {0, 0, 0}, {1, 0, 1}})
}

func TestExample2(t *testing.T) {
	matrix := [][]int{{0, 1, 2, 0}, {3, 4, 5, 2}, {1, 3, 1, 5}}
	setZeroes(matrix)
	checkRows(t, matrix, [][]int{{0, 0, 0, 0}, {0, 4, 5, 0}, {0, 3, 1, 0}})
}
