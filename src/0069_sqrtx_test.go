package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, mySqrt(4), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, mySqrt(8), 2)
}

func TestExample3(t *testing.T) {
	checkEqual(t, mySqrt(0), 0)
}
