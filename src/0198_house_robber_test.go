package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, rob([]int{1, 2, 3, 1}), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, rob([]int{2, 7, 9, 3, 1}), 12)
}

func TestExample3(t *testing.T) {
	checkEqual(t, rob([]int{2, 1, 1, 2}), 4)
}

func TestExample4(t *testing.T) {
	checkEqual(t, rob([]int{0}), 0)
}
