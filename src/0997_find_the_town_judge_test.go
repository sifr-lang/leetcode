package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findJudge(2, [][]int{{1, 2}}), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, findJudge(3, [][]int{{1, 3}, {2, 3}}), 3)
}

func TestExample3(t *testing.T) {
	checkEqual(t, findJudge(3, [][]int{{1, 3}, {2, 3}, {3, 1}}), -1)
}
