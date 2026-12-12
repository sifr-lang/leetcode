package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, findDifference([]int{1, 2, 3}, []int{2, 4, 6}), [][]int{{1, 3}, {4, 6}})
}

func TestExample2(t *testing.T) {
	checkRows(t, findDifference([]int{1, 2, 3, 3}, []int{1, 1, 2, 2}), [][]int{{3}, {}})
}
