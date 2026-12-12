package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, uniquePathsWithObstacles([][]int{{0, 0, 0}, {0, 1, 0}, {0, 0, 0}}), 2)
}
