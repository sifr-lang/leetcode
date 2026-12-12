package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, longestIncreasingPath([][]int{{9, 9, 4}, {6, 6, 8}, {2, 1, 1}}), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, longestIncreasingPath([][]int{{3, 4, 5}, {3, 2, 6}, {2, 2, 1}}), 4)
}

func TestExample3(t *testing.T) {
	checkEqual(t, longestIncreasingPath([][]int{{1}}), 1)
}
