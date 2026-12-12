package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, openLock([]string{"0201", "0101", "0102", "1212", "2002"}, "0202"), 6)
}

func TestExample2(t *testing.T) {
	checkEqual(t, openLock([]string{"8888"}, "0009"), 1)
}

func TestExample3(t *testing.T) {
	checkEqual(t, openLock([]string{"8887", "8889", "8878", "8898", "8788", "8988", "7888", "9888"}, "8888"), -1)
}
