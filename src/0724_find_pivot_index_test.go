package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, pivotIndex([]int{1, 7, 3, 6, 5, 6}), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, pivotIndex([]int{1, 2, 3}), -1)
}
