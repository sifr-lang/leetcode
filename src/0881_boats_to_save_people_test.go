package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, numRescueBoats([]int{1, 2}, 3), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t, numRescueBoats([]int{3, 2, 2, 1}, 3), 3)
}
