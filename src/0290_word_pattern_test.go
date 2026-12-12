package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, wordPattern("abba", "dog cat cat dog"), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, wordPattern("abba", "dog cat cat fish"), false)
}
