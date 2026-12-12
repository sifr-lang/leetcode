package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maximumOddBinaryNumber("010"), "001")
}

func TestExample2(t *testing.T) {
	checkEqual(t, maximumOddBinaryNumber("0101"), "1001")
}
