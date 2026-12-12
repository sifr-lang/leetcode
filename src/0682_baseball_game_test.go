package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, calPoints([]string{"5", "2", "C", "D", "+"}), 30)
}
