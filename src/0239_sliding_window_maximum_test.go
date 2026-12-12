package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, maxSlidingWindow([]int{1, 3, -1, -3, 5, 3, 6, 7}, 3), []int{3, 3, 5, 5, 6, 7})
}

func TestExample2(t *testing.T) {
	checkSlice(t, maxSlidingWindow([]int{1}, 1), []int{1})
}
