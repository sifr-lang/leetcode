package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, listText(reverseList(list(1, 2, 3, 4, 5))), listText(list(5, 4, 3, 2, 1)))
}

func TestExample2(t *testing.T) {
	checkEqual(t, listText(reverseList(list(1, 2))), listText(list(2, 1)))
}

func TestExample3(t *testing.T) {
	checkEqual(t, reverseList(nil), nil)
}
