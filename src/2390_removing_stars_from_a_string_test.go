package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, removeStars("leet**cod*e"), "lecoe")
}
