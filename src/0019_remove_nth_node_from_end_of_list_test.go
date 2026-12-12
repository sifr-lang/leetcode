package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, listText(removeNthFromEnd(list(1, 2, 3, 4, 5), 2)), listText(list(1, 2, 3, 5)))
}

func TestExample2(t *testing.T) {
	checkEqual(t, removeNthFromEnd(list(1), 1), nil)
}

func TestExample3(t *testing.T) {
	checkEqual(t, listText(removeNthFromEnd(list(1, 2), 1)), listText(list(1)))
}
