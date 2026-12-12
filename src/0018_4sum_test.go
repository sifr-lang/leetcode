package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, fourSum([]int{1, 0, -1, 0, -2, 2}, 0), [][]int{{-2, -1, 1, 2}, {-2, 0, 0, 2}, {-1, 0, 0, 1}})
}
