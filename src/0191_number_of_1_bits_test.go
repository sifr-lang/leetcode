package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, hammingWeight(11), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, hammingWeight(128), 1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, hammingWeight(2147483645), 30)
}
