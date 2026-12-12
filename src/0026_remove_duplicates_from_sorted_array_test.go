package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, removeDuplicates([]int{1, 1, 2}), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, removeDuplicates([]int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}), 5)
}
