package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, kClosest([][]int{{1, 3}, {-2, 2}}, 1), [][]int{{-2, 2}})
}

func TestExample2(t *testing.T) {
	checkRows(t, kClosest([][]int{{3, 3}, {5, -1}, {-2, 4}}, 2), [][]int{{3, 3}, {-2, 4}})
}
