package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, listText(rotateRight(list(1, 2, 3, 4, 5), 2)), listText(list(4, 5, 1, 2, 3)))
}

func TestExample2(t *testing.T) {
	checkEqual(t, listText(rotateRight(list(0, 1, 2), 4)), listText(list(2, 0, 1)))
}
