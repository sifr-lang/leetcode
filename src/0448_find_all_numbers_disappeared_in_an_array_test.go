package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, findDisappearedNumbers([]int{4, 3, 2, 7, 8, 2, 3, 1}), []int{5, 6})
}

func TestExample2(t *testing.T) {
	checkSlice(t, findDisappearedNumbers([]int{1, 1}), []int{2})
}
