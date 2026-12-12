package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minPathSum([][]int{{1, 3, 1}, {1, 5, 1}, {4, 2, 1}}), 7)
}
