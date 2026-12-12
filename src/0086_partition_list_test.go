package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, listText(partition(list(1, 4, 3, 2, 5, 2), 3)), listText(list(1, 2, 2, 4, 3, 5)))
}

func TestExample2(t *testing.T) {
	checkEqual(t, listText(partition(list(2, 1), 2)), listText(list(1, 2)))
}
