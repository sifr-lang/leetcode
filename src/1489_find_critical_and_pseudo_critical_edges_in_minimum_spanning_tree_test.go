package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t,
		findCriticalAndPseudoCriticalEdges(5, [][]int{{0, 1, 1}, {1, 2, 1}, {2, 3, 2}, {0, 3, 2}, {0, 4, 3}, {3, 4, 3}, {1, 4, 6}}),
		[][]int{{0, 1}, {2, 3, 4, 5}},
	)
}

func TestExample2(t *testing.T) {
	checkRows(t,
		findCriticalAndPseudoCriticalEdges(4, [][]int{{0, 1, 1}, {1, 2, 1}, {2, 3, 1}, {0, 3, 1}}),
		[][]int{{}, {0, 1, 2, 3}},
	)
}
