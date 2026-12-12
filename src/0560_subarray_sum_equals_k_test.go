package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, subarraySum([]int{1, 1, 1}, 2), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, subarraySum([]int{1, 2, 3}, 3), 2)
}
