package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minimumTotal([][]int{{2}, {3, 4}, {6, 5, 7}, {4, 1, 8, 3}}), 11)
}
