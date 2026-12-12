package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, change(5, []int{1, 2, 5}), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, change(3, []int{2}), 0)
}
