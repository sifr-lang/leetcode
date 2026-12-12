package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, solveNQueens(4), [][]string{{".Q..", "...Q", "Q...", "..Q."}, {"..Q.", "Q...", "...Q", ".Q.."}})
}

func TestExample2(t *testing.T) {
	checkRows(t, solveNQueens(1), [][]string{{"Q"}})
}
