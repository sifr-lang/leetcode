package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, arraySign([]int{-1, -2, -3, -4, 3, 2, 1}), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t, arraySign([]int{1, 5, 0, 2, -3}), 0)
}

func TestExample3(t *testing.T) {
	checkEqual(t, arraySign([]int{-1, 1, -1, 1, -1}), -1)
}
