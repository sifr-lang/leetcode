package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findKthLargest([]int{3, 2, 1, 5, 6, 4}, 2), 5)
}

func TestExample2(t *testing.T) {
	checkEqual(t, findKthLargest([]int{3, 2, 3, 1, 2, 4, 5, 5, 6}, 4), 4)
}
