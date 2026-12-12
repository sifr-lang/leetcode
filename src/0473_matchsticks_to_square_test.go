package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, makesquare([]int{1, 1, 2, 2, 2}), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, makesquare([]int{3, 3, 3, 3, 4}), false)
}
