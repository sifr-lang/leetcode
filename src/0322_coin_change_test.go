package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, coinChange([]int{1, 2, 5}, 11), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, coinChange([]int{2}, 3), -1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, coinChange([]int{1}, 0), 0)
}
