package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, totalNQueens(4), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, totalNQueens(1), 1)
}
