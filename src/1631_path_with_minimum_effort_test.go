package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minimumEffortPath([][]int{{1, 2, 2}, {3, 8, 2}, {5, 3, 5}}), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, minimumEffortPath([][]int{{1, 2, 3}, {3, 8, 4}, {5, 3, 5}}), 1)
}

func TestExample3(t *testing.T) {
	checkEqual(t,
		minimumEffortPath([][]int{{1, 2, 1, 1, 1}, {1, 2, 1, 2, 1}, {1, 2, 1, 2, 1}, {1, 2, 1, 2, 1}, {1, 1, 1, 2, 1}}),
		0,
	)
}
