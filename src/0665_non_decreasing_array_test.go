package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, checkPossibility([]int{4, 2, 3}), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, checkPossibility([]int{4, 2, 1}), false)
}
