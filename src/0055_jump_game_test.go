package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, canJump([]int{2, 3, 1, 1, 4}), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, canJump([]int{3, 2, 1, 0, 4}), false)
}

func TestExample3(t *testing.T) {
	checkEqual(t, canJump([]int{0}), true)
}

func TestExample4(t *testing.T) {
	checkEqual(t, canJump([]int{2, 0, 0}), true)
}
