package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxSubarraySumCircular([]int{1, -2, 3, -2}), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxSubarraySumCircular([]int{5, -3, 5}), 10)
}

func TestExample3(t *testing.T) {
	checkEqual(t, maxSubarraySumCircular([]int{-3, -2, -3}), -2)
}
