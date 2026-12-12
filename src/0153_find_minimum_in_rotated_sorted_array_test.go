package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findMin([]int{3, 4, 5, 1, 2}), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t, findMin([]int{4, 5, 6, 7, 0, 1, 2}), 0)
}
