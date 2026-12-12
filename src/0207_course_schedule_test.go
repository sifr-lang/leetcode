package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, canFinish(2, [][]int{{1, 0}}), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, canFinish(2, [][]int{{1, 0}, {0, 1}}), false)
}
