package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, customSortString("cba", "abcd"), "cbad")
}
