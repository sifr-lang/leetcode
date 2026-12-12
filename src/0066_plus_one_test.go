package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, plusOne([]int{1, 2, 3}), []int{1, 2, 4})
}

func TestExample2(t *testing.T) {
	checkSlice(t, plusOne([]int{9}), []int{1, 0})
}
