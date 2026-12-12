package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxArea([]int{1, 8, 6, 2, 5, 4, 8, 3, 7}), 49)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxArea([]int{1, 1}), 1)
}
