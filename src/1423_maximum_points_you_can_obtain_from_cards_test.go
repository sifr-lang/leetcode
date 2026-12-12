package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxScore([]int{1, 2, 3, 4, 5, 6, 1}, 3), 12)
}
