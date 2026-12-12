package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findGoodStrings(2, "aa", "da", "b"), 51)
}

func TestExample2(t *testing.T) {
	checkEqual(t, findGoodStrings(8, "leetcode", "leetgoes", "leet"), 0)
}

func TestExample3(t *testing.T) {
	checkEqual(t, findGoodStrings(2, "gx", "gz", "x"), 2)
}
