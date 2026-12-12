package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, mergeTriplets([][]int{{2, 5, 3}, {1, 8, 4}, {1, 7, 5}}, []int{2, 7, 5}), true)
}
