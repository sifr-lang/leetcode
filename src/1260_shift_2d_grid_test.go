package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, shiftGrid([][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}, 1), [][]int{{9, 1, 2}, {3, 4, 5}, {6, 7, 8}})
}

func TestExample2(t *testing.T) {
	checkRows(t,
		shiftGrid([][]int{{3, 8, 1, 9}, {19, 7, 2, 5}, {4, 6, 11, 10}, {12, 0, 21, 13}}, 4),
		[][]int{{12, 0, 21, 13}, {3, 8, 1, 9}, {19, 7, 2, 5}, {4, 6, 11, 10}},
	)
}

func TestExample3(t *testing.T) {
	checkRows(t, shiftGrid([][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}, 9), [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}})
}
