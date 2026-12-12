package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, uniquePaths(3, 7), 28)
}

func TestExample2(t *testing.T) {
	checkEqual(t, uniquePaths(3, 2), 3)
}
