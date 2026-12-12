package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, alienOrder([]string{"wrt", "wrf", "er", "ett", "rftt"}), "wertf")
}

func TestExample2(t *testing.T) {
	checkEqual(t, alienOrder([]string{"z", "x"}), "zx")
}

func TestExample3(t *testing.T) {
	checkEqual(t, alienOrder([]string{"z", "x", "z"}), "")
}
