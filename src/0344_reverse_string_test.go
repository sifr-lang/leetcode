package main

import "testing"

func TestExample1(t *testing.T) {
	chars := []byte("hello")
	reverseString(chars)
	checkSlice(t, chars, []byte("olleh"))
}

func TestExample2(t *testing.T) {
	chars := []byte("Hannah")
	reverseString(chars)
	checkSlice(t, chars, []byte("hannaH"))
}
