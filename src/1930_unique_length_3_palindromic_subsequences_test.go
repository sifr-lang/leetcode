package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, countPalindromicSubsequence("aabca"), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, countPalindromicSubsequence("adc"), 0)
}

func TestExample3(t *testing.T) {
	checkEqual(t, countPalindromicSubsequence("bbcbaba"), 4)
}
