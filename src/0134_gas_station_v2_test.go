package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, canCompleteCircuit([]int{1, 2, 3, 4, 5}, []int{3, 4, 5, 1, 2}), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, canCompleteCircuit([]int{2, 3, 4}, []int{3, 4, 3}), -1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, canCompleteCircuit([]int{5, 1, 2, 3, 4}, []int{4, 4, 1, 5, 1}), 4)
}
