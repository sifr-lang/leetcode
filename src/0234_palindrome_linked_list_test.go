package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isPalindrome(list(1, 2, 2, 1)), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isPalindrome(list(1, 2)), false)
}
