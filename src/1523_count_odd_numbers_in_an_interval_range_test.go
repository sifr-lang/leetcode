package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, countOdds(3, 7), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, countOdds(8, 10), 1)
}
