package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findMinArrowShots([][]int{{10, 16}, {2, 8}, {1, 6}, {7, 12}}), 2)
}
