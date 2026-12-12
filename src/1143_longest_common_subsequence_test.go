package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, longestCommonSubsequence("abcde", "ace"), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, longestCommonSubsequence("abc", "def"), 0)
}
