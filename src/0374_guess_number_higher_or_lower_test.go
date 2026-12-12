package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, guessNumber(10), 6)
}

func TestExample2(t *testing.T) {
	checkEqual(t, guessNumber(6), 6)
}
