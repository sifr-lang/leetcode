package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, search([]int{4, 5, 6, 7, 0, 1, 2}, 0), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, search([]int{4, 5, 6, 7, 0, 1, 2}, 3), -1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, search([]int{1}, 0), -1)
}
