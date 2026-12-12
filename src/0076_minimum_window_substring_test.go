package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minWindow("ADOBECODEBANC", "ABC"), "BANC")
}

func TestExample2(t *testing.T) {
	checkEqual(t, minWindow("a", "a"), "a")
}

func TestExample3(t *testing.T) {
	checkEqual(t, minWindow("a", "aa"), "")
}
