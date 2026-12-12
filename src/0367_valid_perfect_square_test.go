package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isPerfectSquare(16), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isPerfectSquare(14), false)
}
