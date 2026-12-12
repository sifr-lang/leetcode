package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, findOrder(2, [][]int{{1, 0}}), []int{0, 1})
}

func TestExample2(t *testing.T) {
	checkSlice(t, findOrder(4, [][]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}}), []int{0, 1, 2, 3})
}

func TestExample3(t *testing.T) {
	checkSlice(t, findOrder(1, [][]int{}), []int{0})
}
