package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, decodeString("3[a]2[bc]"), "aaabcbc")
}

func TestExample2(t *testing.T) {
	checkEqual(t, decodeString("3[a2[c]]"), "accaccacc")
}
