package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, listText(addTwoNumbers(list(2, 4, 3), list(5, 6, 4))), listText(list(7, 0, 8)))
}

func TestExample2(t *testing.T) {
	checkEqual(t, listText(addTwoNumbers(list(0), list(0))), listText(list(0)))
}

func TestExample3(t *testing.T) {
	checkEqual(t, listText(addTwoNumbers(list(9, 9, 9, 9, 9, 9, 9), list(9, 9, 9, 9))), listText(list(8, 9, 9, 9, 0, 0, 0, 1)))
}
