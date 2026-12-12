package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, strStr("sadbutsad", "sad"), 0)
}

func TestExample2(t *testing.T) {
	checkEqual(t, strStr("leetcode", "leeto"), -1)
}
