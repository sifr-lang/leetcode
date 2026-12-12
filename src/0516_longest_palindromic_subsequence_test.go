package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, longestPalindromeSubseq("bbbab"), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, longestPalindromeSubseq("cbbd"), 2)
}
