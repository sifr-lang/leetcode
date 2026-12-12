package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxProduct("leetcodecom"), 9)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxProduct("bb"), 1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, maxProduct("accbcaxxcxx"), 25)
}
