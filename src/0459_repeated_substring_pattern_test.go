package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, repeatedSubstringPattern("abab"), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, repeatedSubstringPattern("aba"), false)
}
