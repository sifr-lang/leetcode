package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, listText(deleteDuplicates(list(1, 1, 2))), listText(list(1, 2)))
}

func TestExample2(t *testing.T) {
	checkEqual(t, listText(deleteDuplicates(list(1, 1, 2, 3, 3))), listText(list(1, 2, 3)))
}
