package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, cloneGraph([][]int{{2, 4}, {1, 3}, {2, 4}, {1, 3}}), [][]int{{2, 4}, {1, 3}, {2, 4}, {1, 3}})
}

func TestExample2(t *testing.T) {
	checkRows(t, cloneGraph([][]int{{}}), [][]int{{}})
}

func TestExample3(t *testing.T) {
	checkRows(t, cloneGraph([][]int{}), [][]int{})
}
