package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, interchangeableRectangles([][]int{{4, 8}, {3, 6}, {10, 20}, {15, 30}}), 6)
}

func TestExample2(t *testing.T) {
	checkEqual(t, interchangeableRectangles([][]int{{4, 5}, {7, 8}}), 0)
}
