package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, longestConsecutive([]int{100, 4, 200, 1, 3, 2}), 4)
}
