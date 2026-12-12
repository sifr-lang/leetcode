package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxCount([]int{1, 6, 5}, 5, 6), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxCount([]int{1, 2, 3, 4, 5, 6, 7}, 8, 1), 0)
}

func TestExample3(t *testing.T) {
	checkEqual(t, maxCount([]int{11}, 7, 50), 7)
}
