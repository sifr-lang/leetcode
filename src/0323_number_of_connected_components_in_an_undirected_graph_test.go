package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, countComponents(5, [][]int{{0, 1}, {1, 2}, {3, 4}}), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, countComponents(5, [][]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}}), 1)
}
