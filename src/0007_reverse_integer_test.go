package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, reverse(123), 321)
}

func TestExample2(t *testing.T) {
	checkEqual(t, reverse(-123), -321)
}

func TestExample3(t *testing.T) {
	checkEqual(t, reverse(120), 21)
}

func TestExample4(t *testing.T) {
	checkEqual(t, reverse(0), 0)
}
