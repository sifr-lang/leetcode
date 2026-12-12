package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isPowerOfTwo(1), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isPowerOfTwo(16), true)
}

func TestExample3(t *testing.T) {
	checkEqual(t, isPowerOfTwo(3), false)
}
