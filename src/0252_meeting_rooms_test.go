package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, canAttendMeetings([][]int{{0, 30}, {5, 10}, {15, 20}}), false)
}

func TestExample2(t *testing.T) {
	checkEqual(t, canAttendMeetings([][]int{{7, 10}, {2, 4}}), true)
}
