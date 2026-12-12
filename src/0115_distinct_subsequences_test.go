package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, numDistinct("rabbbit", "rabbit"), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, numDistinct("babgbag", "bag"), 5)
}
