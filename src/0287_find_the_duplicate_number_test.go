package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findDuplicate([]int{1, 3, 4, 2, 2}), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, findDuplicate([]int{3, 1, 3, 4, 2}), 3)
}
