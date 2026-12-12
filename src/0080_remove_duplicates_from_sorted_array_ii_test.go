package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, removeDuplicates([]int{1, 1, 1, 2, 2, 3}), 5)
}
