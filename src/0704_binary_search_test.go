package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, search([]int{-1, 0, 3, 5, 9, 12}, 9), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, search([]int{-1, 0, 3, 5, 9, 12}, 2), -1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, search([]int{5}, 5), 0)
}

func TestExample4(t *testing.T) {
	checkEqual(t, search([]int{2, 5}, 5), 1)
}
