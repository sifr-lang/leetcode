package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, nextGreaterElement([]int{4, 1, 2}, []int{1, 3, 4, 2}), []int{-1, 3, -1})
}
