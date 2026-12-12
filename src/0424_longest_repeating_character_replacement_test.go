package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, characterReplacement("ABAB", 2), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, characterReplacement("AABABBA", 1), 4)
}
