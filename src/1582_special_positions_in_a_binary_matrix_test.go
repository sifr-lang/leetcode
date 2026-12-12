package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, numSpecial([][]int{{1, 0, 0}, {0, 0, 1}, {1, 0, 0}}), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t, numSpecial([][]int{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}), 3)
}
