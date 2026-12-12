package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, checkIfPrerequisite(2, [][]int{{1, 0}}, [][]int{{0, 1}, {1, 0}}), []bool{false, true})
}

func TestExample2(t *testing.T) {
	checkSlice(t, checkIfPrerequisite(2, [][]int{}, [][]int{{1, 0}, {0, 1}}), []bool{false, false})
}

func TestExample3(t *testing.T) {
	checkSlice(t, checkIfPrerequisite(3, [][]int{{1, 2}, {1, 0}, {2, 0}}, [][]int{{1, 0}, {1, 2}}), []bool{true, true})
}
