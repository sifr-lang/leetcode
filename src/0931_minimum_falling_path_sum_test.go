package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minFallingPathSum([][]int{{2, 1, 3}, {6, 5, 4}, {7, 8, 9}}), 13)
}

func TestExample2(t *testing.T) {
	checkEqual(t, minFallingPathSum([][]int{{-19, 57}, {-40, -5}}), -59)
}
