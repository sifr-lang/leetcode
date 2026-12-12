package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, largestNumber([]int{10, 2}), "210")
}

func TestExample2(t *testing.T) {
	checkEqual(t, largestNumber([]int{3, 30, 34, 5, 9}), "9534330")
}
