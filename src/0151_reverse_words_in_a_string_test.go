package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, reverseWords("the sky is blue"), "blue is sky the")
}
