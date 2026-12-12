package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, convertToTitle(1), "A")
}

func TestExample2(t *testing.T) {
	checkEqual(t, convertToTitle(28), "AB")
}

func TestExample3(t *testing.T) {
	checkEqual(t, convertToTitle(701), "ZY")
}
