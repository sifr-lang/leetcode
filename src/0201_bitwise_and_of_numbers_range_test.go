package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, rangeBitwiseAnd(5, 7), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, rangeBitwiseAnd(0, 0), 0)
}

func TestExample3(t *testing.T) {
	checkEqual(t, rangeBitwiseAnd(1, 2147483647), 0)
}
