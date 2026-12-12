package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, lengthOfLIS([]int{10, 9, 2, 5, 3, 7, 101, 18}), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, lengthOfLIS([]int{0, 1, 0, 3, 2, 3}), 4)
}

func TestExample3(t *testing.T) {
	checkEqual(t, lengthOfLIS([]int{7, 7, 7, 7, 7, 7, 7}), 1)
}

func TestExample4(t *testing.T) {
	checkEqual(t, lengthOfLIS([]int{1}), 1)
}
