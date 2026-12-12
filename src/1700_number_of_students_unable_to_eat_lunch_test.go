package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, countStudents([]int{1, 1, 0, 0}, []int{0, 1, 0, 1}), 0)
}
