package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, islandPerimeter([][]int{{0, 1, 0, 0}, {1, 1, 1, 0}, {0, 1, 0, 0}, {1, 1, 0, 0}}), 16)
}

func TestExample2(t *testing.T) {
	checkEqual(t, islandPerimeter([][]int{{1}}), 4)
}

func TestExample3(t *testing.T) {
	checkEqual(t, islandPerimeter([][]int{{1, 0}}), 4)
}
