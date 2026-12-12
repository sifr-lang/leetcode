package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, carFleet(12, []int{10, 8, 0, 5, 3}, []int{2, 4, 1, 1, 3}), 3)
}
