package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, tribonacci(4), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, tribonacci(25), 1389537)
}
