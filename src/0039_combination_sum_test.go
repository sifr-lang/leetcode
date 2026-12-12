package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, combinationSum([]int{2, 3, 6, 7}, 7), [][]int{{2, 2, 3}, {7}})
}
