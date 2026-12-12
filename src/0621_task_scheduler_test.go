package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, leastInterval([]byte("AAABBB"), 2), 8)
}

func TestExample2(t *testing.T) {
	checkEqual(t, leastInterval([]byte("ACABDB"), 1), 6)
}

func TestExample3(t *testing.T) {
	checkEqual(t, leastInterval([]byte("AAABBB"), 3), 10)
}
