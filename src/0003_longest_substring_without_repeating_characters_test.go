package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, lengthOfLongestSubstring("abcabcbb"), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, lengthOfLongestSubstring("bbbbb"), 1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, lengthOfLongestSubstring("pwwkew"), 3)
}
