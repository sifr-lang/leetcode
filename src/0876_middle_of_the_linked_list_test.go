package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, listText(middleNode(list(1, 2, 3, 4, 5))), listText(list(3, 4, 5)))
}

func TestExample2(t *testing.T) {
	checkEqual(t, listText(middleNode(list(1, 2, 3, 4, 5, 6))), listText(list(4, 5, 6)))
}
