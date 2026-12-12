package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, getConcatenation([]int{1, 2, 1}), []int{1, 2, 1, 1, 2, 1})
}

func TestExample2(t *testing.T) {
	checkSlice(t, getConcatenation([]int{1, 3, 2, 1}), []int{1, 3, 2, 1, 1, 3, 2, 1})
}
