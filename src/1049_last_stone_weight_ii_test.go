package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, lastStoneWeightII([]int{2, 7, 4, 1, 8, 1}), 1)
}
