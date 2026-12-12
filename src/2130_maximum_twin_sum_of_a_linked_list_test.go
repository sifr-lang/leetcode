package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, pairSum(list(5, 4, 2, 1)), 6)
}

func TestExample2(t *testing.T) {
	checkEqual(t, pairSum(list(4, 2, 2, 3)), 7)
}

func TestExample3(t *testing.T) {
	checkEqual(t, pairSum(list(1, 100000)), 100001)
}
