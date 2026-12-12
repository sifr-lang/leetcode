package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isIsomorphic("egg", "add"), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isIsomorphic("foo", "bar"), false)
}
