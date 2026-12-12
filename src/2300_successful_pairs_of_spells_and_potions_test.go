package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, successfulPairs([]int{5, 1, 3}, []int{1, 2, 3, 4, 5}, 7), []int{4, 0, 3})
}
