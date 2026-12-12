package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, majorityElement([]int{3, 2, 3}), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, majorityElement([]int{2, 2, 1, 1, 1, 2, 2}), 2)
}

func TestExample3(t *testing.T) {
	checkEqual(t, majorityElement([]int{1}), 1)
}

func TestExample4(t *testing.T) {
	checkEqual(t, majorityElement([]int{6, 5, 5}), 5)
}
