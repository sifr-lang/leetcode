package main

import "testing"

func TestExample1(t *testing.T) {
	head := list(1, 2, 3, 4)
	reorderList(head)
	checkEqual(t, listText(head), listText(list(1, 4, 2, 3)))
}

func TestExample2(t *testing.T) {
	head := list(1, 2, 3, 4, 5)
	reorderList(head)
	checkEqual(t, listText(head), listText(list(1, 5, 2, 4, 3)))
}
