package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, combinationSum4([]int{1, 2, 3}, 4), 7)
}
