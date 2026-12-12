package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, zeroFilledSubarray([]int{1, 3, 0, 0, 2, 0, 0, 4}), 6)
}

func TestExample2(t *testing.T) {
	checkEqual(t, zeroFilledSubarray([]int{0, 0, 0, 2, 0, 0}), 9)
}
