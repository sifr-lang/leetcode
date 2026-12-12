package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, findAllPeople(6, [][]int{{1, 2, 5}, {2, 3, 8}, {1, 5, 10}}, 1), []int{0, 1, 2, 3, 5})
}

func TestExample2(t *testing.T) {
	checkSlice(t, findAllPeople(4, [][]int{{3, 1, 3}, {1, 2, 2}, {0, 3, 3}}, 3), []int{0, 1, 3})
}

func TestExample3(t *testing.T) {
	checkSlice(t, findAllPeople(5, [][]int{{3, 4, 2}, {1, 2, 1}, {2, 3, 1}}, 1), []int{0, 1, 2, 3, 4})
}
