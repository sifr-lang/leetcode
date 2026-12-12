package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findNumberOfLIS([]int{1, 3, 5, 4, 7}), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, findNumberOfLIS([]int{2, 2, 2, 2, 2}), 5)
}
