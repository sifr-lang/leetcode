package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, sortArray([]int{5, 2, 3, 1}), []int{1, 2, 3, 5})
}
