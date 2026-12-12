package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxCoins([]int{3, 1, 5, 8}), 167)
}
