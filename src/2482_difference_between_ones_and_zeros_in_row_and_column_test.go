package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, onesMinusZeros([][]int{{0, 1, 1}, {1, 0, 1}, {0, 0, 1}}), [][]int{{0, 0, 4}, {0, 0, 4}, {-2, -2, 2}})
}

func TestExample2(t *testing.T) {
	checkRows(t, onesMinusZeros([][]int{{1, 1, 1}, {1, 1, 1}}), [][]int{{5, 5, 5}, {5, 5, 5}})
}
