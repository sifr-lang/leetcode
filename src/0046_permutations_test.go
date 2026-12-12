package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, permute([]int{1, 2, 3}), [][]int{{3, 2, 1}, {2, 3, 1}, {1, 3, 2}, {3, 1, 2}, {2, 1, 3}, {1, 2, 3}})
}
