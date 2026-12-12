package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, jump([]int{2, 3, 1, 1, 4}), 2)
}

func TestExample2(t *testing.T) {
	checkEqual(t, jump([]int{2, 3, 0, 1, 4}), 2)
}

func TestExample3(t *testing.T) {
	checkEqual(t, jump([]int{1, 2, 3}), 2)
}

func TestExample4(t *testing.T) {
	checkEqual(t, jump([]int{0}), 0)
}
