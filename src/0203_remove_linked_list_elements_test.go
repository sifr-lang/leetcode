package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, listText(removeElements(list(1, 2, 6, 3, 4, 5, 6), 6)), listText(list(1, 2, 3, 4, 5)))
}

func TestExample2(t *testing.T) {
	checkEqual(t, removeElements(nil, 1), nil)
}

func TestExample3(t *testing.T) {
	checkEqual(t, removeElements(list(7, 7, 7, 7), 7), nil)
}
