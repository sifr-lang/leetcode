package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, listText(reverseBetween(list(1, 2, 3, 4, 5), 2, 4)), "1->4->3->2->5")
}

func TestExample2(t *testing.T) {
	checkEqual(t, listText(reverseBetween(list(5), 1, 1)), "5")
}
