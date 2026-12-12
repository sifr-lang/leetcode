package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, twoSum([]int{2, 7, 11, 15}, 9), []int{1, 2})
}

func TestExample2(t *testing.T) {
	checkSlice(t, twoSum([]int{2, 3, 4}, 6), []int{1, 3})
}
