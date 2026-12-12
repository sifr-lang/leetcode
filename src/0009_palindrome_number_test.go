package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isPalindrome(121), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isPalindrome(-121), false)
}

func TestExample3(t *testing.T) {
	checkEqual(t, isPalindrome(10), false)
}

func TestExample4(t *testing.T) {
	checkEqual(t, isPalindrome(0), true)
}

func TestExample5(t *testing.T) {
	checkEqual(t, isPalindrome(12321), true)
}
