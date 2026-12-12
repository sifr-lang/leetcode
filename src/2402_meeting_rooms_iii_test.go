package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, mostBooked(2, [][]int{{0, 10}, {1, 5}, {2, 7}, {3, 4}}), 0)
}

func TestExample2(t *testing.T) {
	checkEqual(t, mostBooked(3, [][]int{{1, 20}, {2, 10}, {3, 5}, {4, 9}, {6, 8}}), 1)
}
