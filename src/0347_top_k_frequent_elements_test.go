package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, topKFrequent([]int{1, 1, 1, 2, 2, 3}, 2), []int{1, 2})
}

func TestExample2(t *testing.T) {
	checkSlice(t, topKFrequent([]int{1}, 1), []int{1})
}

func TestExample3(t *testing.T) {
	checkSlice(t, topKFrequent([]int{1, 2, 1, 2, 1, 2, 3, 1, 3, 2}, 2), []int{1, 2})
}
