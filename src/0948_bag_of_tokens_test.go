package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, bagOfTokensScore([]int{100}, 50), 0)
}

func TestExample2(t *testing.T) {
	checkEqual(t, bagOfTokensScore([]int{200, 100}, 150), 1)
}
