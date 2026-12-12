package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, wordBreak("leetcode", []string{"leet", "code"}), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, wordBreak("applepenapple", []string{"apple", "pen"}), true)
}
