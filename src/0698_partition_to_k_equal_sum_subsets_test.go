package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, canPartitionKSubsets([]int{4, 3, 2, 3, 5, 2, 1}, 4), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, canPartitionKSubsets([]int{1, 2, 3, 4}, 3), false)
}
