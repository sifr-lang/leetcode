package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, listText(swapPairs(list(1, 2, 3, 4))), listText(list(2, 1, 4, 3)))
}

func TestExample2(t *testing.T) {
	checkEqual(t, swapPairs(nil), nil)
}

func TestExample3(t *testing.T) {
	checkEqual(t, listText(swapPairs(list(1))), listText(list(1)))
}
