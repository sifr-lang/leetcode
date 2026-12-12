package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxProduct([]int{3, 4, 5, 2}), 12)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxProduct([]int{1, 5, 4, 5}), 16)
}
