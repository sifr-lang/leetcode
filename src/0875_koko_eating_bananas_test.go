package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minEatingSpeed([]int{3, 6, 7, 11}, 8), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, minEatingSpeed([]int{30, 11, 23, 4, 20}, 5), 30)
}
