package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, insert([][]int{{1, 3}, {6, 9}}, []int{2, 5}), [][]int{{1, 5}, {6, 9}})
}

func TestExample2(t *testing.T) {
	checkRows(t, insert([][]int{{1, 2}, {3, 5}, {6, 7}, {8, 10}, {12, 16}}, []int{4, 8}), [][]int{{1, 2}, {3, 10}, {12, 16}})
}
