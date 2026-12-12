package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, search([]int{2, 5, 6, 0, 0, 1, 2}, 0), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, search([]int{2, 5, 6, 0, 0, 1, 2}, 3), false)
}
