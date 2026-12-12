package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxAscendingSum([]int{10, 20, 30, 5, 10, 50}), 65)
}
