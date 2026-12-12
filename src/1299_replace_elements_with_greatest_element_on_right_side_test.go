package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, replaceElements([]int{17, 18, 5, 4, 6, 1}), []int{18, 6, 6, 6, 1, -1})
}
