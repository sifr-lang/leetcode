package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, containsDuplicate([]int{1, 2, 3, 1}), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, containsDuplicate([]int{1, 2, 3, 4}), false)
}
