package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, threeSumClosest([]int{-1, 2, 1, -4}, 1), 2)
}
