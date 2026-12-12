package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxProfit([]int{7, 1, 5, 3, 6, 4}), 7)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxProfit([]int{1, 2, 3, 4, 5}), 4)
}

func TestExample3(t *testing.T) {
	checkEqual(t, maxProfit([]int{7, 6, 4, 3, 1}), 0)
}
