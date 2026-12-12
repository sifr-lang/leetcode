package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxVowels("abciiidef", 3), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxVowels("aeiou", 2), 2)
}
