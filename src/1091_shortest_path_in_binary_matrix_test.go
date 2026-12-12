package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, shortestPathBinaryMatrix([][]int{{0, 1}, {1, 0}}), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, shortestPathBinaryMatrix([][]int{{0, 0, 0}, {1, 1, 0}, {1, 1, 0}}), 4)
}

func TestExample3(t *testing.T) {
	checkEqual(t, shortestPathBinaryMatrix([][]int{{1, 0, 0}, {1, 1, 0}, {1, 1, 0}}), -1)
}
