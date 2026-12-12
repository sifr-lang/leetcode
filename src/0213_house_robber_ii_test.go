package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, rob([]int{2, 3, 2}), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, rob([]int{1, 2, 3, 1}), 4)
}
