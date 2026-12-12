package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minCostConnectPoints([][]int{{0, 0}, {2, 2}, {3, 10}, {5, 2}, {7, 0}}), 20)
}

func TestExample2(t *testing.T) {
	checkEqual(t, minCostConnectPoints([][]int{{3, 12}, {-2, 5}, {-4, 1}}), 18)
}
