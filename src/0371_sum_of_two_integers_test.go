package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, getSum(1, 2), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, getSum(2, 3), 5)
}
