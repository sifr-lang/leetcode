package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, numSubmatrixSumTarget([][]int{{0, 1, 0}, {1, 1, 1}, {0, 1, 0}}, 0), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, numSubmatrixSumTarget([][]int{{1, -1}, {-1, 1}}, 0), 5)
}

func TestExample3(t *testing.T) {
	checkEqual(t, numSubmatrixSumTarget([][]int{{904}}, 0), 0)
}
