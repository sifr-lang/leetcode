package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, numIslands([][]byte{[]byte("11110"), []byte("11010"), []byte("11000"), []byte("00000")}), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t, numIslands([][]byte{[]byte("11000"), []byte("11000"), []byte("00100"), []byte("00011")}), 3)
}
