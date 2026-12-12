package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, merge([][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}), [][]int{{1, 6}, {8, 10}, {15, 18}})
}
