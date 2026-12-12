package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, getOrder([][]int{{1, 2}, {2, 4}, {3, 2}, {4, 1}}), []int{0, 2, 3, 1})
}

func TestExample2(t *testing.T) {
	checkSlice(t, getOrder([][]int{{7, 10}, {7, 12}, {7, 5}, {7, 4}, {7, 2}}), []int{4, 3, 2, 0, 1})
}
