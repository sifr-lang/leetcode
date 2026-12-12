package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findMaxForm([]string{"10", "0001", "111001", "1", "0"}, 5, 3), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, findMaxForm([]string{"10", "0", "1"}, 1, 1), 2)
}
