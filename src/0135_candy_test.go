package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, candy([]int{1, 0, 2}), 5)
}

func TestExample2(t *testing.T) {
	checkEqual(t, candy([]int{1, 2, 2}), 4)
}
