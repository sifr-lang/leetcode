package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, distinctNames([]string{"coffee", "donuts", "time", "toffee"}), 6)
}

func TestExample2(t *testing.T) {
	checkEqual(t, distinctNames([]string{"lack", "back"}), 0)
}
