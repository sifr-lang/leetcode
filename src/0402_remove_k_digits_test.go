package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, removeKdigits("1432219", 3), "1219")
}

func TestExample2(t *testing.T) {
	checkEqual(t, removeKdigits("10200", 1), "200")
}

func TestExample3(t *testing.T) {
	checkEqual(t, removeKdigits("10", 2), "0")
}
