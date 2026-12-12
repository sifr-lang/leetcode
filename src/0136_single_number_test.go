package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, singleNumber([]int{2, 2, 1}), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t, singleNumber([]int{4, 1, 2, 1, 2}), 4)
}
