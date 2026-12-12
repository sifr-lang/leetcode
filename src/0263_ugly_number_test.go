package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isUgly(6), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isUgly(1), true)
}

func TestExample3(t *testing.T) {
	checkEqual(t, isUgly(14), false)
}
