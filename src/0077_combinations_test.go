package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, combine(4, 2), [][]int{{1, 2}, {1, 3}, {1, 4}, {2, 3}, {2, 4}, {3, 4}})
}
