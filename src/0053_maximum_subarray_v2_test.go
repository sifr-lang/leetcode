package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxSubArray([]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}), 6)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxSubArray([]int{1}), 1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, maxSubArray([]int{5, 4, -1, 7, 8}), 23)
}

func TestExample4(t *testing.T) {
	checkEqual(t, maxSubArray([]int{-1}), -1)
}

func TestExample5(t *testing.T) {
	checkEqual(t, maxSubArray([]int{-2, -1}), -1)
}
