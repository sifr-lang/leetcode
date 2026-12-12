package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, topologicalSort([][]int{{0}}, []int{0}, 0), []int{})
}
