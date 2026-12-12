package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, permuteUnique([]int{1, 1, 2}), [][]int{{1, 1, 2}, {1, 2, 1}, {2, 1, 1}})
}
