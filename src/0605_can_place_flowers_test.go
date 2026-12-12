package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, canPlaceFlowers([]int{1, 0, 0, 0, 1}, 1), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, canPlaceFlowers([]int{1, 0, 0, 0, 1}, 2), false)
}

func TestExample3(t *testing.T) {
	checkEqual(t, canPlaceFlowers([]int{0, 0, 1, 0, 0}, 1), true)
}

func TestExample4(t *testing.T) {
	checkEqual(t, canPlaceFlowers([]int{0}, 1), true)
}
