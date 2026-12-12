package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, hasAllCodes("00110110", 2), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, hasAllCodes("0110", 1), true)
}

func TestExample3(t *testing.T) {
	checkEqual(t, hasAllCodes("0110", 2), false)
}
