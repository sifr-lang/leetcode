package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, countBits(2), []int{0, 1, 1})
}

func TestExample2(t *testing.T) {
	checkSlice(t, countBits(5), []int{0, 1, 1, 2, 1, 2})
}
