package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, checkSubarraySum([]int{23, 2, 4, 6, 7}, 6), true)
}
