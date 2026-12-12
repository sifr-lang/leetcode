package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, shortestSubarray([]int{1}, 1), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t, shortestSubarray([]int{1, 2}, 4), -1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, shortestSubarray([]int{2, -1, 2}, 3), 3)
}
