package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, countVowelPermutation(1), 5)
}

func TestExample2(t *testing.T) {
	checkEqual(t, countVowelPermutation(2), 10)
}

func TestExample3(t *testing.T) {
	checkEqual(t, countVowelPermutation(5), 68)
}
