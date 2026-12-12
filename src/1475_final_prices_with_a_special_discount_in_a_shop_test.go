package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, finalPrices([]int{8, 4, 6, 2, 3}), []int{4, 2, 4, 2, 3})
}
