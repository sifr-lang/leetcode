package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxFrequency([]int{1, 2, 4}, 5), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxFrequency([]int{1, 4, 8, 13}, 5), 2)
}

func TestExample3(t *testing.T) {
	checkEqual(t, maxFrequency([]int{3, 9, 6}, 2), 1)
}
