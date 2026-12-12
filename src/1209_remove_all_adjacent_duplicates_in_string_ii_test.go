package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, removeDuplicates("abcd", 2), "abcd")
}

func TestExample2(t *testing.T) {
	checkEqual(t, removeDuplicates("deeedbbcccbdaa", 3), "aa")
}
