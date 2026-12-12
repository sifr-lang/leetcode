package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, listText(sortList(list(4, 2, 1, 3))), listText(list(1, 2, 3, 4)))
}

func TestExample2(t *testing.T) {
	checkEqual(t, listText(sortList(list(-1, 5, 3, 4, 0))), listText(list(-1, 0, 3, 4, 5)))
}

func TestExample3(t *testing.T) {
	checkEqual(t, sortList(nil), nil)
}
