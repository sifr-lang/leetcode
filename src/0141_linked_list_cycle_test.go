package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, hasCycle(list(0)), false)
}
