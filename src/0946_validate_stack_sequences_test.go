package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, validateStackSequences([]int{1, 2, 3, 4, 5}, []int{4, 5, 3, 2, 1}), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, validateStackSequences([]int{1, 2, 3, 4, 5}, []int{4, 3, 5, 1, 2}), false)
}
