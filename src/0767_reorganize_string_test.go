package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, reorganizeString("aab"), "aba")
}

func TestExample2(t *testing.T) {
	checkEqual(t, reorganizeString("aaab"), "")
}
