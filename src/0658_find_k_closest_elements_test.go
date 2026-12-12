package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, findClosestElements([]int{1, 2, 3, 4, 5}, 4, 3), []int{1, 2, 3, 4})
}
