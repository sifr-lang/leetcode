package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isAnagram("anagram", "nagaram"), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isAnagram("rat", "car"), false)
}
