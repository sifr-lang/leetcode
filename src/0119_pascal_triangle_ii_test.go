package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, getRow(3), []int{1, 3, 3, 1})
}

func TestExample2(t *testing.T) {
	checkSlice(t, getRow(0), []int{1})
}
