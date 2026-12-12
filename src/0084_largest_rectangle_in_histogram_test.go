package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, largestRectangleArea([]int{2, 1, 5, 6, 2, 3}), 10)
}

func TestExample2(t *testing.T) {
	checkEqual(t, largestRectangleArea([]int{2, 4}), 4)
}
