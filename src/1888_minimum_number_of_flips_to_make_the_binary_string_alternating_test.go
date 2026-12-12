package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minFlips("111000"), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, minFlips("010"), 0)
}

func TestExample3(t *testing.T) {
	checkEqual(t, minFlips("1110"), 1)
}
