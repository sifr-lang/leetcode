package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, validTree(5, [][]int{{0, 1}, {0, 2}, {0, 3}, {1, 4}}), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, validTree(5, [][]int{{0, 1}, {1, 2}, {2, 3}, {1, 3}, {1, 4}}), false)
}

func TestExample3(t *testing.T) {
	checkEqual(t, validTreeDSU(5, [][]int{{0, 1}, {0, 2}, {0, 3}, {1, 4}}), true)
}

func TestExample4(t *testing.T) {
	checkEqual(t, validTreeDSU(5, [][]int{{0, 1}, {1, 2}, {2, 3}, {1, 3}, {1, 4}}), false)
}
