package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, fib(0), 0)
}

func TestExample2(t *testing.T) {
	checkEqual(t, fib(1), 1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, fib(2), 1)
}

func TestExample4(t *testing.T) {
	checkEqual(t, fib(3), 2)
}

func TestExample5(t *testing.T) {
	checkEqual(t, fib(4), 3)
}

func TestExample6(t *testing.T) {
	checkEqual(t, fib(10), 55)
}

func TestExample7(t *testing.T) {
	checkEqual(t, fib(20), 6765)
}
