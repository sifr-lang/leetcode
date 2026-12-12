package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, listText(mergeTwoLists(list(1, 2, 4), list(1, 3, 4))), listText(list(1, 1, 2, 3, 4, 4)))
}

func TestExample2(t *testing.T) {
	checkEqual(t, mergeTwoLists(nil, nil), nil)
}

func TestExample3(t *testing.T) {
	checkEqual(t, listText(mergeTwoLists(nil, list(0))), listText(list(0)))
}
