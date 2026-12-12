package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maximumDetonation([][]int{{2, 1, 3}, {6, 1, 4}}), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maximumDetonation([][]int{{1, 1, 5}, {10, 10, 5}}), 1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, maximumDetonation([][]int{{1, 2, 3}, {2, 3, 1}, {3, 4, 2}, {4, 5, 3}, {5, 6, 4}}), 5)
}
