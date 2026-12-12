package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, subsetsWithDup([]int{1, 2, 2}), [][]int{{1, 2, 2}, {1, 2}, {1}, {2, 2}, {2}, {}})
}
