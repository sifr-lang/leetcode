package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, removeElement([]int{3, 2, 2, 3}, 3), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, removeElement([]int{0, 1, 2, 2, 3, 0, 4, 2}, 2), 5)
}
