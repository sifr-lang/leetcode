package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxLength([]string{"un", "iq", "ue"}), 4)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxLength([]string{"cha", "r", "act", "ers"}), 6)
}

func TestExample3(t *testing.T) {
	checkEqual(t, maxLength([]string{"abcdefghijklmnopqrstuvwxyz"}), 26)
}
