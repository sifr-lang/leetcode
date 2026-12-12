package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minDistance("horse", "ros"), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, minDistance("intention", "execution"), 5)
}
