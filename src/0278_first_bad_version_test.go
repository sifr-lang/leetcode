package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, firstBadVersion(5), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, firstBadVersion(4), 4)
}
