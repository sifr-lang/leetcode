package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxProfit([]int{1, 2, 3, 0, 2}), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxProfit([]int{1}), 0)
}
