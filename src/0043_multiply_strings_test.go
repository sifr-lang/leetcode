package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, multiply("2", "3"), "6")
}

func TestExample2(t *testing.T) {
	checkEqual(t, multiply("123", "456"), "56088")
}
