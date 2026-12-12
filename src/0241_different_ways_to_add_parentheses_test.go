package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, diffWaysToCompute("2-1-1"), []int{2, 0})
}
