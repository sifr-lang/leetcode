package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findMaximizedCapital(2, 0, []int{1, 2, 3}, []int{0, 1, 1}), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, findMaximizedCapital(3, 0, []int{1, 2, 3}, []int{0, 1, 2}), 6)
}
