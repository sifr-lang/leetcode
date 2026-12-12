package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t,
		pacificAtlantic([][]int{{1, 2, 2, 3, 5}, {3, 2, 3, 4, 4}, {2, 4, 5, 3, 1}, {6, 7, 1, 4, 5}, {5, 1, 1, 2, 4}}),
		[][]int{{0, 4}, {1, 3}, {1, 4}, {2, 2}, {3, 0}, {3, 1}, {4, 0}},
	)
}

func TestExample2(t *testing.T) {
	checkRows(t, pacificAtlantic([][]int{{1}}), [][]int{{0, 0}})
}
