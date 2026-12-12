package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, sum(12, 5), 17)
}

func TestExample2(t *testing.T) {
	checkEqual(t, sum(-10, 4), -6)
}
