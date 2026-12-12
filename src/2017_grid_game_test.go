package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, gridGame([][]int{{2, 5, 4}, {1, 5, 1}}), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, gridGame([][]int{{3, 3, 1}, {8, 5, 2}}), 4)
}

func TestExample3(t *testing.T) {
	checkEqual(t, gridGame([][]int{{1, 3, 1, 15}, {1, 3, 3, 1}}), 7)
}
