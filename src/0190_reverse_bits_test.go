package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, reverseBits(43261596), 964176192)
}

func TestExample2(t *testing.T) {
	checkEqual(t, reverseBits(4294967293), 3221225471)
}
