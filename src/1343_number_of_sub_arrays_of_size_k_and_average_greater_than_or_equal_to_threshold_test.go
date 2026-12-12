package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, numOfSubarrays([]int{2, 1, 5, 6, 0, 9, 8}, 3, 4), 3)
}
