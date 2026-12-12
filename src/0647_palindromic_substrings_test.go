package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, countSubstrings("abc"), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, countSubstrings("aaa"), 6)
}
