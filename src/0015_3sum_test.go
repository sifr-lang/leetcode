package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, threeSum([]int{-1, 0, 1, 2, -1, -4}), [][]int{{-1, -1, 2}, {-1, 0, 1}})
}
