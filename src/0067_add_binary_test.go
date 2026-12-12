package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, addBinary("11", "1"), "100")
}

func TestExample2(t *testing.T) {
	checkEqual(t, addBinary("1010", "1011"), "10101")
}
