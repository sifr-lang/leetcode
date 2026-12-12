package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isNStraightHand([]int{1, 2, 3, 6, 2, 3, 4, 7, 8}, 3), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isNStraightHand([]int{1, 2, 3, 4, 5}, 4), false)
}
