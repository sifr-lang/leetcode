package main

import (
	"slices"
	"testing"
)

func TestExample1(t *testing.T) {
	if got := longestPalindrome("babad"); !slices.Contains([]string{"bab", "aba"}, got) {
		t.Fatalf("got %q, want bab or aba", got)
	}
}

func TestExample2(t *testing.T) {
	checkEqual(t, longestPalindrome("cbbd"), "bb")
}
