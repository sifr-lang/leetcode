package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, furthestBuilding([]int{4, 2, 7, 6, 9, 14, 12}, 5, 1), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, furthestBuilding([]int{4, 12, 2, 7, 3, 18, 20, 3, 19}, 10, 2), 7)
}

func TestExample3(t *testing.T) {
	checkEqual(t, furthestBuilding([]int{14, 3, 19, 3}, 17, 0), 3)
}
