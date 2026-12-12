package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isMatch("aa", "a"), false)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isMatch("aa", "*"), true)
}

func TestExample3(t *testing.T) {
	checkEqual(t, isMatch("cb", "?a"), false)
}
