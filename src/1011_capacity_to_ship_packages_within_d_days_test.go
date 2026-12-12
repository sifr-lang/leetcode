package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, shipWithinDays([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 5), 15)
}
