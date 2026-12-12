package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, numSubarraysWithSum([]int{1, 0, 1, 0, 1}, 2), 4)
}
