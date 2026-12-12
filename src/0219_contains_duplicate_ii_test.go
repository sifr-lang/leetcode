package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, containsNearbyDuplicate([]int{1, 2, 3, 1}, 3), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, containsNearbyDuplicate([]int{1, 2, 3, 1, 2, 3}, 2), false)
}
