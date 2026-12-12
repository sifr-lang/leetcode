package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isMonotonic([]int{1, 2, 2, 3}), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isMonotonic([]int{6, 5, 4, 4}), true)
}

func TestExample3(t *testing.T) {
	checkEqual(t, isMonotonic([]int{1, 3, 2}), false)
}
