package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isInterleave("aabcc", "dbbca", "aadbbcbcac"), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isInterleave("aabcc", "dbbca", "aadbbbaccc"), false)
}
