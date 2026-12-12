package main

import "testing"

func TestExample1(t *testing.T) {
	rooms := [][]int{
		{2147483647, -1, 0, 2147483647},
		{2147483647, 2147483647, 2147483647, -1},
		{2147483647, -1, 2147483647, -1},
		{0, -1, 2147483647, 2147483647},
	}
	wallsAndGates(rooms)
	checkRows(t, rooms, [][]int{{3, -1, 0, 1}, {2, 2, 1, -1}, {1, -1, 2, -1}, {0, -1, 3, 4}})
}

func TestExample2(t *testing.T) {
	rooms := [][]int{{-1}}
	wallsAndGates(rooms)
	checkRows(t, rooms, [][]int{{-1}})
}
