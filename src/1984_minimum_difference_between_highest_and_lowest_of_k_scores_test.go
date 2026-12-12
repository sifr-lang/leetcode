package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minimumDifference([]int{90}, 1), 0)
}
