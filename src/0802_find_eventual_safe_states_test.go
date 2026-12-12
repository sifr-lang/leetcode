package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, eventualSafeNodes([][]int{{1, 2}, {2, 3}, {5}, {0}, {5}, {}, {}}), []int{2, 4, 5, 6})
}

func TestExample2(t *testing.T) {
	checkSlice(t, eventualSafeNodes([][]int{{1, 2, 3, 4}, {1, 2}, {3, 4}, {0, 4}, {}}), []int{4})
}
