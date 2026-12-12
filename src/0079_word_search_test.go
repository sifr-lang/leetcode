package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, exist([][]byte{[]byte("ABCE"), []byte("SFCS"), []byte("ADEE")}, "ABCCED"), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, exist([][]byte{[]byte("ABCE"), []byte("SFCS"), []byte("ADEE")}, "SEE"), true)
}

func TestExample3(t *testing.T) {
	checkEqual(t, exist([][]byte{[]byte("ABCE"), []byte("SFCS"), []byte("ADEE")}, "ABCB"), false)
}
