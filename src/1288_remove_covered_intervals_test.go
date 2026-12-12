package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, removeCoveredIntervals([][]int{{1, 4}, {3, 6}, {2, 8}}), 2)
}
