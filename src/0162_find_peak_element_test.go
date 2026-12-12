package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findPeakElement([]int{1, 2, 3, 1}), 2)
}
