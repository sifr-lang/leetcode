package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, singleNonDuplicate([]int{1, 1, 2, 3, 3, 4, 4, 8, 8}), 2)
}
