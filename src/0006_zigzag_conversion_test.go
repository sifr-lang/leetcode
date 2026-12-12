package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, convert("PAYPALISHIRING", 3), "PAHNAPLSIIGYIR")
}

func TestExample2(t *testing.T) {
	checkEqual(t, convert("A", 1), "A")
}
