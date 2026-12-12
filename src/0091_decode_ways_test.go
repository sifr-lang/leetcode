package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, numDecodings("12"), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, numDecodings("226"), 3)
}

func TestExample3(t *testing.T) {
	checkEqual(t, numDecodings("06"), 0)
}
