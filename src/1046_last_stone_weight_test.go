package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, lastStoneWeight([]int{2, 7, 4, 1, 8, 1}), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t, lastStoneWeight([]int{1}), 1)
}
