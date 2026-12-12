package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, sortedSquares([]int{-4, -1, 0, 3, 10}), []int{0, 1, 9, 16, 100})
}
