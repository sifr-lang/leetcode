package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, missingNumber([]int{3, 0, 1}), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, missingNumber([]int{0, 1}), 2)
}
