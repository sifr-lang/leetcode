package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minReorder(6, [][]int{{0, 1}, {1, 3}, {2, 3}, {4, 0}, {4, 5}}), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, minReorder(5, [][]int{{1, 0}, {1, 2}, {3, 2}, {3, 4}}), 2)
}

func TestExample3(t *testing.T) {
	checkEqual(t, minReorder(3, [][]int{{1, 0}, {2, 0}}), 0)
}
