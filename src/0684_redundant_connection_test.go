package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, findRedundantConnection([][]int{{1, 2}, {1, 3}, {2, 3}}), []int{2, 3})
}

func TestExample2(t *testing.T) {
	checkSlice(t, findRedundantConnection([][]int{{1, 2}, {2, 3}, {3, 4}, {1, 4}, {1, 5}}), []int{1, 4})
}
