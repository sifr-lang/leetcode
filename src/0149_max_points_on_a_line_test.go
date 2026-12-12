package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxPoints([][]int{{1, 1}, {2, 2}, {3, 3}}), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxPoints([][]int{{1, 1}, {3, 2}, {5, 3}, {4, 1}, {2, 3}, {1, 4}}), 4)
}
