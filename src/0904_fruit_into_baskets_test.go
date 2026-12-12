package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, totalFruit([]int{1, 2, 1}), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, totalFruit([]int{0, 1, 2, 2}), 3)
}

func TestExample3(t *testing.T) {
	checkEqual(t, totalFruit([]int{1, 2, 3, 2, 2}), 4)
}
