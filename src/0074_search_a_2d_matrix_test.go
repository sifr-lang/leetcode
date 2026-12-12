package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, searchMatrix([][]int{{1, 3, 5, 7}, {10, 11, 16, 20}, {23, 30, 34, 60}}, 3), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, searchMatrix([][]int{{1, 3, 5, 7}, {10, 11, 16, 20}, {23, 30, 34, 60}}, 13), false)
}
