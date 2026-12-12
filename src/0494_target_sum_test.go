package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findTargetSumWays([]int{1, 1, 1, 1, 1}, 3), 5)
}
