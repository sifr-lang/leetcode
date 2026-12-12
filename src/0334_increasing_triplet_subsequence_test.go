package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, increasingTriplet([]int{1, 2, 3, 4, 5}), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, increasingTriplet([]int{5, 4, 3, 2, 1}), false)
}
