package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, encode([]string{"Hello", "World"}), "5#Hello5#World")
}

func TestExample2(t *testing.T) {
	checkEqual(t, encode([]string{""}), "0#")
}
