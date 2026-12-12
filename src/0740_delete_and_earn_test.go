package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, deleteAndEarn([]int{3, 4, 2}), 6)
}

func TestExample2(t *testing.T) {
	checkEqual(t, deleteAndEarn([]int{2, 2, 3, 3, 3, 4}), 9)
}
