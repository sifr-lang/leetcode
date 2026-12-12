package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minMeetingRooms([][]int{{0, 30}, {5, 10}, {15, 20}}), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, minMeetingRooms([][]int{{7, 10}, {2, 4}}), 1)
}
