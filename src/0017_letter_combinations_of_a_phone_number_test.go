package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, letterCombinations("23"), []string{"ad", "ae", "af", "bd", "be", "bf", "cd", "ce", "cf"})
}
