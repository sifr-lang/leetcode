package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, orangesRotting([][]int{{2, 1, 1}, {1, 1, 0}, {0, 1, 1}}), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, orangesRotting([][]int{{2, 1, 1}, {0, 1, 1}, {1, 0, 1}}), -1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, orangesRotting([][]int{{0, 2}}), 0)
}
