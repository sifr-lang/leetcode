package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minimizeMax([]int{10, 1, 2, 7, 1, 3}, 2), 1)
}
