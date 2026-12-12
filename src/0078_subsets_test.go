package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, subsets([]int{1, 2, 3}), [][]int{{1, 2, 3}, {1, 2}, {1, 3}, {1}, {2, 3}, {2}, {3}, {}})
}
