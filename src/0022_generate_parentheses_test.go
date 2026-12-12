package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, generateParenthesis(3), []string{"((()))", "(()())", "(())()", "()(())", "()()()"})
}
