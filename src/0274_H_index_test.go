package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, hIndex([]int{3, 0, 6, 1, 5}), 3)
}
