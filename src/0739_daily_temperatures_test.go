package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, dailyTemperatures([]int{73, 74, 75, 71, 69, 72, 76, 73}), []int{1, 1, 4, 2, 1, 1, 0, 0})
}
