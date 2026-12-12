package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, searchRange([]int{5, 7, 7, 8, 8, 10}, 8), []int{3, 4})
}

func TestExample2(t *testing.T) {
	checkSlice(t, searchRange([]int{5, 7, 7, 8, 8, 10}, 6), []int{-1, -1})
}
