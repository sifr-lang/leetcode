package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, checkInclusion("ab", "eidbaooo"), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, checkInclusion("ab", "eidboaoo"), false)
}
