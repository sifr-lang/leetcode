package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maximalSquare([][]byte{[]byte("10100"), []byte("10111"), []byte("11111"), []byte("10010")}), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maximalSquare([][]byte{[]byte("01"), []byte("10")}), 1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, maximalSquare([][]byte{[]byte("0")}), 0)
}
