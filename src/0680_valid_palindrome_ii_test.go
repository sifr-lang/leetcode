package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, validPalindrome("aba"), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, validPalindrome("abca"), true)
}

func TestExample3(t *testing.T) {
	checkEqual(t, validPalindrome("abc"), false)
}
