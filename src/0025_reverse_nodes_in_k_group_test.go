package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, listText(reverseKGroup(list(1, 2, 3, 4, 5), 2)), listText(list(2, 1, 4, 3, 5)))
}

func TestExample2(t *testing.T) {
	checkEqual(t, listText(reverseKGroup(list(1, 2, 3, 4, 5), 3)), listText(list(3, 2, 1, 4, 5)))
}
