package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, canPartition([]int{1, 5, 11, 5}), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, canPartition([]int{1, 2, 3, 5}), false)
}
