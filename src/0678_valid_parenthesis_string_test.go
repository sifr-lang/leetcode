package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, checkValidString("()"), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, checkValidString("(*)"), true)
}

func TestExample3(t *testing.T) {
	checkEqual(t, checkValidString("(*))"), true)
}
