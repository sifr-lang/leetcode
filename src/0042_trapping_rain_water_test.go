package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, trap([]int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}), 6)
}

func TestExample2(t *testing.T) {
	checkEqual(t, trap([]int{4, 2, 0, 3, 2, 5}), 9)
}
