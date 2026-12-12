package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, listText(swapNodes(list(1, 2, 3, 4, 5), 2)), listText(list(1, 4, 3, 2, 5)))
}

func TestExample2(t *testing.T) {
	checkEqual(t, listText(swapNodes(list(7, 9, 6, 6, 7, 8, 3, 0, 9, 5), 5)), listText(list(7, 9, 6, 6, 8, 7, 3, 0, 9, 5)))
}
