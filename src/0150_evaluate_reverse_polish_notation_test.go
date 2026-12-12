package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, evalRPN([]string{"2", "1", "+", "3", "*"}), 9)
}
