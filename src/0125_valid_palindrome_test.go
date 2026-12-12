package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isPalindrome("A man, a plan, a canal: Panama"), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isPalindrome("race a car"), false)
}
