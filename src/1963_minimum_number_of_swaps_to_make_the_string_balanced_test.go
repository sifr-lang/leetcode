package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minSwaps("][]["), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t, minSwaps("[][][]"), 0)
}
