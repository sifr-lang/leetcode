package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, findAnagrams("cbaebabacd", "abc"), []int{0, 6})
}

func TestExample2(t *testing.T) {
	checkSlice(t, findAnagrams("abab", "ab"), []int{0, 1, 2})
}
