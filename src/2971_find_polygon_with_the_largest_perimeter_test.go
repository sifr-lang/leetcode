package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, largestPerimeter([]int{5, 5, 5}), 15)
}

func TestExample2(t *testing.T) {
	checkEqual(t, largestPerimeter([]int{1, 12, 1, 2, 5, 50, 3}), 12)
}
