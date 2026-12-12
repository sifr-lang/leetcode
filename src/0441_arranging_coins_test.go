package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, arrangeCoins(5), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, arrangeCoins(8), 3)
}
