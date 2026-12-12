package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, firstMissingPositive([]int{1, 2, 0}), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, firstMissingPositive([]int{3, 4, -1, 1}), 2)
}

func TestExample3(t *testing.T) {
	checkEqual(t, firstMissingPositive([]int{7, 8, 9, 11, 12}), 1)
}
