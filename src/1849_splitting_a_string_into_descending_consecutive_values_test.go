package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, splitString("1234"), false)
}

func TestExample2(t *testing.T) {
	checkEqual(t, splitString("050043"), true)
}
