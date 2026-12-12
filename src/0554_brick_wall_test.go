package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, leastBricks([][]int{{1, 2, 2, 1}, {3, 1, 2}, {1, 3, 2}, {2, 4}, {3, 1, 2}, {1, 3, 1, 1}}), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, leastBricks([][]int{{1}, {1}, {1}}), 3)
}
