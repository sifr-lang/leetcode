package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t, partition("aab"), [][]string{{"a", "a", "b"}, {"aa", "b"}})
}
