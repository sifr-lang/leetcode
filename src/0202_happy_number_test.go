package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isHappy(19), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isHappy(2), false)
}
