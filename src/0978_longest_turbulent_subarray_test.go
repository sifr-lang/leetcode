package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxTurbulenceSize([]int{9, 4, 2, 10, 7, 8, 8, 1, 9}), 5)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxTurbulenceSize([]int{100}), 1)
}
