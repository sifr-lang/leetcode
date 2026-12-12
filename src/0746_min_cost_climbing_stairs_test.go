package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minCostClimbingStairs([]int{10, 15, 20}), 15)
}
