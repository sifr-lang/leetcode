package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxProduct([]int{2, 3, -2, 4}), 6)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxProduct([]int{-2, 0, -1}), 0)
}

func TestExample3(t *testing.T) {
	checkEqual(t, maxProduct([]int{-2, 3, -4}), 24)
}

func TestExample4(t *testing.T) {
	checkEqual(t, maxProduct([]int{2, -5, -2, -4, 3}), 24)
}
