package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minimumLength("ca"), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, minimumLength("cabaabac"), 0)
}
