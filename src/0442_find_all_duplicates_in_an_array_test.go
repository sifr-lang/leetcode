package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, findDuplicates([]int{4, 3, 2, 7, 8, 2, 3, 1}), []int{2, 3})
}

func TestExample2(t *testing.T) {
	checkSlice(t, findDuplicates([]int{1, 1, 2}), []int{1})
}

func TestExample3(t *testing.T) {
	checkSlice(t, findDuplicates([]int{1}), []int{})
}
