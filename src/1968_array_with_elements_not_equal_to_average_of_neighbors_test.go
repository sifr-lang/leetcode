package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, rearrangeArray([]int{3, 1, -2, -5, 2, -4}), []int{-5, 1, -4, 2, -2, 3})
}
