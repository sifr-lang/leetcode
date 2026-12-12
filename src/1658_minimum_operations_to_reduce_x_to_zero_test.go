package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minOperations([]int{1, 1, 4, 2, 3}, 5), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, minOperations([]int{5, 6, 7, 8, 9}, 4), -1)
}
