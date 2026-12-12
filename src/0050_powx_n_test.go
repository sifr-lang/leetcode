package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, myPow(2.0, 10), 1024.0)
}

func TestExample2(t *testing.T) {
	checkEqual(t, myPow(2.0, -2), 0.25)
}
