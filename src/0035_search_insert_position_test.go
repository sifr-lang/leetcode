package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, searchInsert([]int{1, 3, 5, 6}, 5), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, searchInsert([]int{1, 3, 5, 6}, 2), 1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, searchInsert([]int{1, 3, 5, 6}, 7), 4)
}
