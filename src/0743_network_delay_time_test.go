package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, networkDelayTime([][]int{{2, 1, 1}, {2, 3, 1}, {3, 4, 1}}, 4, 2), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, networkDelayTime([][]int{{1, 2, 1}}, 2, 1), 1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, networkDelayTime([][]int{{1, 2, 1}}, 2, 2), -1)
}
