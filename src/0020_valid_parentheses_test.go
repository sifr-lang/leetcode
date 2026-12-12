package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isValid("()"), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isValid("()[]{}"), true)
}

func TestExample3(t *testing.T) {
	checkEqual(t, isValid("(]"), false)
}
