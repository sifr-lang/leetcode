package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, bestClosingTime("YYNY"), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, bestClosingTime("NNNNN"), 0)
}
