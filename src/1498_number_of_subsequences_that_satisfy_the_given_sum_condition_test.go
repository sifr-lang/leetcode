package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, numSubseq([]int{3, 5, 6, 7}, 9), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, numSubseq([]int{3, 3, 6, 8}, 10), 6)
}

func TestExample3(t *testing.T) {
	checkEqual(t, numSubseq([]int{2, 3, 3, 4, 6, 7}, 12), 61)
}
