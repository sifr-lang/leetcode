package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, partitionString("abacbc"), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, partitionString("ssssss"), 6)
}
