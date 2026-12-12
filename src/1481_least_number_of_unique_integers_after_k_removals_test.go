package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findLeastNumOfUniqueInts([]int{5, 5, 4}, 1), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t, findLeastNumOfUniqueInts([]int{4, 3, 1, 1, 3, 3, 2}, 3), 2)
}
