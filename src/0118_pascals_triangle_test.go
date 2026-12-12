package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, generate(5), [][]int{{1}, {1, 1}, {1, 2, 1}, {1, 3, 3, 1}, {1, 4, 6, 4, 1}})
}
