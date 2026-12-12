package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, intersection([]int{1, 2, 2, 1}, []int{2, 2}), []int{2})
}

func TestExample2(t *testing.T) {
	checkSlice(t, intersection([]int{4, 9, 5}, []int{9, 4, 9, 8, 4}), []int{9, 4})
}
