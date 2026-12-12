package main

import "testing"

func TestExample1(t *testing.T) {
	board := [][]byte{[]byte("XXXX"), []byte("XOOX"), []byte("XXOX"), []byte("XOXX")}
	solve(board)
	checkRows(t, board, [][]byte{[]byte("XXXX"), []byte("XXXX"), []byte("XXXX"), []byte("XOXX")})
}

func TestExample2(t *testing.T) {
	board := [][]byte{[]byte("X")}
	solve(board)
	checkRows(t, board, [][]byte{[]byte("X")})
}
