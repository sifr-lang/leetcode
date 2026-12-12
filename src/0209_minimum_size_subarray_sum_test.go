package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minSubArrayLen(7, []int{2, 3, 1, 2, 4, 3}), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, minSubArrayLen(4, []int{1, 4, 4}), 1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, minSubArrayLen(11, []int{1, 1, 1, 1, 1, 1, 1, 1}), 0)
}
