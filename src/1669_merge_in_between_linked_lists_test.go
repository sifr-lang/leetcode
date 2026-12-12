package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		listText(mergeInBetween(list(10, 1, 13, 6, 9, 5), 3, 4, list(1000000, 1000001, 1000002))),
		listText(list(10, 1, 13, 1000000, 1000001, 1000002, 5)),
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t,
		listText(mergeInBetween(list(0, 1, 2, 3, 4, 5, 6), 2, 5, list(1000000, 1000001, 1000002, 1000003, 1000004))),
		listText(list(0, 1, 1000000, 1000001, 1000002, 1000003, 1000004, 6)),
	)
}
