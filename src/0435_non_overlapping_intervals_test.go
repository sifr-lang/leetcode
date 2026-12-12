package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, eraseOverlapIntervals([][]int{{1, 2}, {2, 3}, {3, 4}, {1, 3}}), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t, eraseOverlapIntervals([][]int{{1, 2}, {1, 2}, {1, 2}}), 2)
}
