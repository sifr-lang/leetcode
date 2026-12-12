package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isAlienSorted([]string{"hello", "leetcode"}, "hlabcdefgijkmnopqrstuvwxyz"), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isAlienSorted([]string{"word", "world", "row"}, "worldabcefghijkmnpqstuvxyz"), false)
}

func TestExample3(t *testing.T) {
	checkEqual(t, isAlienSorted([]string{"apple", "app"}, "abcdefghijklmnopqrstuvwxyz"), false)
}
