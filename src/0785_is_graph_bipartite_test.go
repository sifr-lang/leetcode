package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isBipartiteBFS([][]int{{1, 2, 3}, {0, 2}, {0, 1, 3}, {0, 2}}), false)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isBipartiteBFS([][]int{{1, 3}, {0, 2}, {1, 3}, {0, 2}}), true)
}
