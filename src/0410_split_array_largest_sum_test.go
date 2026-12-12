package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, splitArray([]int{7, 2, 5, 10, 8}, 2), 18)
}
