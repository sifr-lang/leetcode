package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, numEnclaves([][]int{{0, 0, 0, 0}, {1, 0, 1, 0}, {0, 1, 1, 0}, {0, 0, 0, 0}}), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, numEnclaves([][]int{{0, 1, 1, 0}, {0, 0, 1, 0}, {0, 0, 1, 0}, {0, 0, 0, 0}}), 0)
}
