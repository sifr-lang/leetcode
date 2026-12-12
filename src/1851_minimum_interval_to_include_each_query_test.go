package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, minInterval([][]int{{1, 4}, {2, 4}, {3, 6}, {4, 4}}, []int{2, 3, 4, 5}), []int{3, 3, 1, 4})
}

func TestExample2(t *testing.T) {
	checkSlice(t, minInterval([][]int{{2, 3}, {2, 5}, {1, 8}, {20, 25}}, []int{2, 19, 5, 22}), []int{2, -1, 4, 6})
}
