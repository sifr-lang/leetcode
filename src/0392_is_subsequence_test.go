package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isSubsequence("abc", "ahbgdc"), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isSubsequence("axc", "ahbgdc"), false)
}

func TestExample3(t *testing.T) {
	checkEqual(t, isSubsequence("", "ahbgdc"), true)
}

func TestExample4(t *testing.T) {
	checkEqual(t, isSubsequence("ace", "abcde"), true)
}
