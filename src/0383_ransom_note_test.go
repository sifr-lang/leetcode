package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, canConstruct("a", "b"), false)
}

func TestExample2(t *testing.T) {
	checkEqual(t, canConstruct("aa", "aab"), true)
}
