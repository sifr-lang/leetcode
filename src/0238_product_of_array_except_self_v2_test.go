package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, productExceptSelf([]int{1, 2, 3, 4}), []int{24, 12, 8, 6})
}

func TestExample2(t *testing.T) {
	checkSlice(t, productExceptSelf([]int{-1, 1, 0, -3, 3}), []int{0, 0, 9, 0, 0})
}

func TestExample3(t *testing.T) {
	checkSlice(t, productExceptSelf([]int{2, 3}), []int{3, 2})
}
