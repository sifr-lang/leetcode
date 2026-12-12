package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, find132pattern([]int{1, 2, 3, 4}), false)
}

func TestExample2(t *testing.T) {
	checkEqual(t, find132pattern([]int{3, 1, 4, 2}), true)
}
