package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, canTraverseAllPairs([]int{2, 3, 6}), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, canTraverseAllPairs([]int{3, 9, 5}), false)
}

func TestExample3(t *testing.T) {
	checkEqual(t, canTraverseAllPairs([]int{4, 3, 12, 8}), true)
}
